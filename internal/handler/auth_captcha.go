package handler

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const captchaLifetime = 3 * time.Minute
const captchaAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
const captchaPrefix = "auth:login:captcha:"

type captchaRecord struct {
	hash    string
	expires time.Time
}

type loginCaptchaStore struct {
	redis *redis.Client
	mu    sync.Mutex
	items map[string]captchaRecord
}

// SetCaptchaRedis configures a shared store when the deployment has Redis.
func (h *AuthHandler) SetCaptchaRedis(client *redis.Client) {
	h.captcha = &loginCaptchaStore{redis: client, items: make(map[string]captchaRecord)}
}

func (s *loginCaptchaStore) put(ctx context.Context, id, hash string) error {
	if s.redis != nil {
		return s.redis.Set(ctx, captchaPrefix+id, hash, captchaLifetime).Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for key, value := range s.items {
		if !value.expires.After(now) {
			delete(s.items, key)
		}
	}
	if len(s.items) >= 10000 {
		return errors.New("captcha capacity reached")
	}
	s.items[id] = captchaRecord{hash: hash, expires: now.Add(captchaLifetime)}
	return nil
}

func (s *loginCaptchaStore) take(ctx context.Context, id string) (string, error) {
	if s.redis != nil {
		value, err := s.redis.GetDel(ctx, captchaPrefix+id).Result()
		if errors.Is(err, redis.Nil) {
			return "", nil
		}
		return value, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.items[id]
	delete(s.items, id)
	if !ok || !value.expires.After(time.Now()) {
		return "", nil
	}
	return value.hash, nil
}

func captchaDigest(id, answer string) string {
	sum := sha256.Sum256([]byte(id + ":" + strings.ToUpper(strings.TrimSpace(answer))))
	return hex.EncodeToString(sum[:])
}

func randomCaptchaText() (string, error) {
	var out strings.Builder
	for i := 0; i < 5; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(captchaAlphabet))))
		if err != nil {
			return "", err
		}
		out.WriteByte(captchaAlphabet[n.Int64()])
	}
	return out.String(), nil
}

func renderCaptcha(answer string) (string, error) {
	const width, height, scale = 160, 56, 3
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{241, 248, 255, 255}}, image.Point{}, draw.Src)
	// Light noise and independently positioned letters keep the image readable.
	noise := make([]byte, 900)
	if _, err := rand.Read(noise); err != nil {
		return "", err
	}
	for i := 0; i < len(noise); i += 3 {
		x, y := int(noise[i])%width, int(noise[i+1])%height
		img.Set(x, y, color.RGBA{130 + noise[i+2]%65, 175 + noise[i+2]%50, 205 + noise[i+2]%45, 255})
	}
	for i, char := range answer {
		src := image.NewRGBA(image.Rect(0, 0, 7, 13))
		draw.Draw(src, src.Bounds(), image.Transparent, image.Point{}, draw.Src)
		d := font.Drawer{Dst: src, Src: image.NewUniform(color.RGBA{15, 55 + uint8(i*5), 100, 255}), Face: basicfont.Face7x13, Dot: fixed.P(0, 11)}
		d.DrawString(string(char))
		x0, y0 := 22+i*24, 7+int(noise[i])%6
		for y := 0; y < 13; y++ {
			for x := 0; x < 7; x++ {
				if _, _, _, a := src.At(x, y).RGBA(); a == 0 {
					continue
				}
				draw.Draw(img, image.Rect(x0+x*scale, y0+y*scale, x0+(x+1)*scale, y0+(y+1)*scale), &image.Uniform{C: src.At(x, y)}, image.Point{}, draw.Src)
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// LoginCaptcha issues a short-lived, one-use challenge for password login.
func (h *AuthHandler) LoginCaptcha(c *gin.Context) {
	idBytes := make([]byte, 24)
	if _, err := rand.Read(idBytes); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "CAPTCHA_UNAVAILABLE"})
		return
	}
	id := hex.EncodeToString(idBytes)
	answer, err := randomCaptchaText()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "CAPTCHA_UNAVAILABLE"})
		return
	}
	img, err := renderCaptcha(answer)
	if err != nil || h.captcha == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "CAPTCHA_UNAVAILABLE"})
		return
	}
	if err := h.captcha.put(c.Request.Context(), id, captchaDigest(id, answer)); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "CAPTCHA_UNAVAILABLE"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"id": id, "image": img})
}

func (h *AuthHandler) validateLoginCaptcha(ctx context.Context, id, answer string) (bool, error) {
	if h.captcha == nil {
		return false, errors.New("captcha store unavailable")
	}
	decoded, err := hex.DecodeString(id)
	if err != nil || len(decoded) != 24 {
		return false, nil
	}
	stored, err := h.captcha.take(ctx, id)
	if err != nil {
		return false, err
	}
	actual := captchaDigest(id, answer)
	return stored != "" && subtle.ConstantTimeCompare([]byte(stored), []byte(actual)) == 1, nil
}
