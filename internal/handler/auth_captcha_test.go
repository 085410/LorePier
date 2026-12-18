package handler

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/085410/lorepier/internal/types"
	"github.com/085410/lorepier/internal/types/interfaces"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestCaptchaSingleUseAndExpiry(t *testing.T) {
	for _, shared := range []bool{false, true} {
		t.Run(map[bool]string{false: "memory", true: "redis"}[shared], func(t *testing.T) {
			ctx := context.Background()
			store := &loginCaptchaStore{items: make(map[string]captchaRecord)}
			var server *miniredis.Miniredis
			if shared {
				server = miniredis.RunT(t)
				store.redis = redis.NewClient(&redis.Options{Addr: server.Addr()})
				t.Cleanup(func() { _ = store.redis.Close() })
			}
			h := &AuthHandler{captcha: store}
			id := strings.Repeat("ab", 24)
			require.NoError(t, store.put(ctx, id, captchaDigest(id, "AB234")))
			ok, err := h.validateLoginCaptcha(ctx, id, "ab234")
			require.NoError(t, err)
			require.True(t, ok)
			ok, err = h.validateLoginCaptcha(ctx, id, "AB234")
			require.NoError(t, err)
			require.False(t, ok)

			require.NoError(t, store.put(ctx, id, captchaDigest(id, "AB234")))
			ok, err = h.validateLoginCaptcha(ctx, id, "wrong")
			require.NoError(t, err)
			require.False(t, ok)
			ok, err = h.validateLoginCaptcha(ctx, id, "AB234")
			require.NoError(t, err)
			require.False(t, ok)

			require.NoError(t, store.put(ctx, id, captchaDigest(id, "AB234")))
			if shared {
				server.FastForward(captchaLifetime + time.Second)
			} else {
				store.mu.Lock()
				store.items[id] = captchaRecord{hash: captchaDigest(id, "AB234"), expires: time.Now().Add(-time.Second)}
				store.mu.Unlock()
			}
			ok, err = h.validateLoginCaptcha(ctx, id, "AB234")
			require.NoError(t, err)
			require.False(t, ok)
		})
	}
}

func TestCaptchaCannotBeUsedConcurrently(t *testing.T) {
	store := &loginCaptchaStore{items: make(map[string]captchaRecord)}
	h := &AuthHandler{captcha: store}
	id := strings.Repeat("cd", 24)
	require.NoError(t, store.put(context.Background(), id, captchaDigest(id, "AB234")))
	var wg sync.WaitGroup
	results := make(chan bool, 20)
	for i := 0; i < cap(results); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, _ := h.validateLoginCaptcha(context.Background(), id, "AB234")
			results <- ok
		}()
	}
	wg.Wait()
	close(results)
	successes := 0
	for ok := range results {
		if ok {
			successes++
		}
	}
	require.Equal(t, 1, successes)
}

func TestLoginCaptchaResponseAndMissingChallenge(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &AuthHandler{captcha: &loginCaptchaStore{items: make(map[string]captchaRecord)}}
	router := gin.New()
	router.GET("/captcha", h.LoginCaptcha)
	router.POST("/login", h.Login)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/captcha", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	var response struct {
		ID    string `json:"id"`
		Image string `json:"image"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	require.Len(t, response.ID, 48)
	require.True(t, strings.HasPrefix(response.Image, "data:image/png;base64,"))
	imageBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(response.Image, "data:image/png;base64,"))
	require.NoError(t, err)
	_, err = png.Decode(bytes.NewReader(imageBytes))
	require.NoError(t, err)

	w = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"username":"alice","password":"password1"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.JSONEq(t, `{"error":"CAPTCHA_INVALID"}`, w.Body.String())
}

type captchaTestUsers struct {
	interfaces.UserService
	calls int
}

func (s *captchaTestUsers) Login(_ context.Context, req *types.LoginRequest) (*types.LoginResponse, error) {
	s.calls++
	return &types.LoginResponse{Success: true, User: &types.User{ID: "user-1", Username: req.Username}}, nil
}

func TestLoginRequiresValidUnusedCaptcha(t *testing.T) {
	gin.SetMode(gin.TestMode)
	users := &captchaTestUsers{}
	store := &loginCaptchaStore{items: make(map[string]captchaRecord)}
	h := &AuthHandler{userService: users, captcha: store}
	router := gin.New()
	router.POST("/login", h.Login)
	id := strings.Repeat("ef", 24)
	require.NoError(t, store.put(context.Background(), id, captchaDigest(id, "AB234")))
	body := `{"username":"alice","password":"password1","captcha_id":"` + id + `","captcha_code":"ab234"}`
	request := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		return w
	}
	require.Equal(t, http.StatusOK, request().Code)
	require.Equal(t, 1, users.calls)
	require.Equal(t, http.StatusBadRequest, request().Code)
	require.Equal(t, 1, users.calls)
}
