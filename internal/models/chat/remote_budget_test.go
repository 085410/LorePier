package chat

import (
	"testing"

	"github.com/085410/lorepier/internal/models/api/openaicompletions"
	"github.com/085410/lorepier/internal/types"
	"github.com/stretchr/testify/require"
)

func TestRemoteChatHonorsModelOutputLimit(t *testing.T) {
	model, err := NewRemoteChat(&ChatConfig{
		ModelName: "glm-5.3-flash",
		Provider:  "zhipu",
		APIKey:    "test-key",
	})
	require.NoError(t, err)
	client, ok := model.(*openaicompletions.Client)
	require.True(t, ok)

	for _, stream := range []bool{true, false} {
		body, err := client.BuildRequestBody(nil, &ChatOptions{MaxCompletionTokens: 200000}, stream)
		require.NoError(t, err)
		require.Equal(t, 131072, body["max_tokens"])
		require.NotContains(t, body, "max_completion_tokens")

		body, err = client.BuildRequestBody(nil, &ChatOptions{MaxCompletionTokens: 4096}, stream)
		require.NoError(t, err)
		require.Equal(t, 4096, body["max_tokens"])

		body, err = client.BuildRequestBody(nil, nil, stream)
		require.NoError(t, err)
		require.NotContains(t, body, "max_tokens")
	}
}

func TestRemoteChatHonorsSavedOutputLimit(t *testing.T) {
	model, err := NewRemoteChat(ConfigFromModel(&types.Model{
		Name: "glm-5.3-flash",
		Parameters: types.ModelParameters{
			Provider: "zhipu", APIKey: "test-key", MaxOutputTokens: 8192,
		},
	}, "", ""))
	require.NoError(t, err)
	client, ok := model.(*openaicompletions.Client)
	require.True(t, ok)
	body, err := client.BuildRequestBody(nil, &ChatOptions{MaxCompletionTokens: 100000}, true)
	require.NoError(t, err)
	require.Equal(t, 8192, body["max_tokens"])
}
