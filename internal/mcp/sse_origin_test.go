package mcp

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

type originTestTransport struct{ calls int }

func (t *originTestTransport) RoundTrip(*http.Request) (*http.Response, error) {
	t.calls++
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
}

func TestSSEEndpointOrigin(t *testing.T) {
	origin, err := url.Parse("https://tools.example.test/sse")
	require.NoError(t, err)
	base := &originTestTransport{}
	client := &http.Client{Transport: sseOriginTransport{origin: origin, base: base}}
	for _, endpoint := range []string{
		"http://tools.example.test/messages",
		"https://tools.example.test:8443/messages",
		"https://other.example.test/messages",
		"https://user@tools.example.test/messages",
	} {
		_, err := client.Post(endpoint, "application/json", http.NoBody)
		require.ErrorContains(t, err, "configured origin")
	}
	require.Zero(t, base.calls)
	res, err := client.Post("https://TOOLS.example.test/messages?session=one", "application/json", http.NoBody)
	require.NoError(t, err)
	res.Body.Close()
	require.Equal(t, 1, base.calls)
}
