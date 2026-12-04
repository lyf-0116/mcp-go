package mcp

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNeedsInputRecognizesStrippedResultType(t *testing.T) {
	requests := InputRequests{"who": NewRootsInputRequest()}

	assert.True(t, (&InputRequiredResult{
		MultiRoundTripResult: MultiRoundTripResult{InputRequests: requests},
	}).NeedsInput())
	assert.True(t, (&CallToolResult{
		MultiRoundTripResult: MultiRoundTripResult{InputRequests: requests},
	}).NeedsInput())
	assert.True(t, (&GetPromptResult{
		MultiRoundTripResult: MultiRoundTripResult{InputRequests: requests},
	}).NeedsInput())
	assert.True(t, (&ReadResourceResult{
		MultiRoundTripResult: MultiRoundTripResult{InputRequests: requests},
	}).NeedsInput())
	assert.True(t, (&CallToolResult{
		MultiRoundTripResult: MultiRoundTripResult{InputRequests: InputRequests{}},
	}).NeedsInput())

	assert.True(t, (&CallToolResult{
		MultiRoundTripResult: MultiRoundTripResult{RequestState: "retry-later"},
	}).NeedsInput())
	assert.False(t, (&CallToolResult{}).NeedsInput())
}

func TestParseStrippedInputRequiredResults(t *testing.T) {
	wire := `{
		"inputRequests": {"who": {"method": "roots/list"}},
		"requestState": "state-token"
	}`

	t.Run("tools/call", func(t *testing.T) {
		raw := json.RawMessage(wire)
		result, err := ParseCallToolResult(&raw)
		require.NoError(t, err)
		assert.True(t, result.NeedsInput())
		assert.Equal(t, "state-token", result.RequestState)
		require.Contains(t, result.InputRequests, "who")
		assert.Empty(t, result.Content)
	})

	t.Run("prompts/get", func(t *testing.T) {
		raw := json.RawMessage(wire)
		result, err := ParseGetPromptResult(&raw)
		require.NoError(t, err)
		assert.True(t, result.NeedsInput())
		assert.Equal(t, "state-token", result.RequestState)
		require.Contains(t, result.InputRequests, "who")
	})

	t.Run("resources/read", func(t *testing.T) {
		raw := json.RawMessage(wire)
		result, err := ParseReadResourceResult(&raw)
		require.NoError(t, err)
		assert.True(t, result.NeedsInput())
		assert.Equal(t, "state-token", result.RequestState)
		require.Contains(t, result.InputRequests, "who")
		assert.Empty(t, result.Contents)
	})

	t.Run("present but empty input requests", func(t *testing.T) {
		raw := json.RawMessage(`{"inputRequests":{}}`)
		result, err := ParseCallToolResult(&raw)
		require.NoError(t, err)
		assert.True(t, result.NeedsInput())
		assert.Empty(t, result.InputRequests)
	})
}
