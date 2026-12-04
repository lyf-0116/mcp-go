package client

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestMultiRoundTripAccumulatesResponsesPerState(t *testing.T) {
	elicitation := func(message string) mcp.InputRequest {
		return mcp.NewElicitationInputRequest(mcp.ElicitationParams{Message: message})
	}
	rounds := []struct {
		state    string
		requests mcp.InputRequests
		final    bool
	}{
		{state: "s1", requests: mcp.InputRequests{"first": elicitation("first?")}},
		{state: "s1", requests: mcp.InputRequests{"second": elicitation("second?")}},
		{state: "s2", requests: mcp.InputRequests{"third": elicitation("third?")}},
		{final: true},
	}

	c := NewClient(nil, WithElicitationHandler(acceptingElicitationHandler{}))
	var sent []mcp.MultiRoundTripParams
	send := func(_ context.Context, params mcp.MultiRoundTripParams) (*mcp.CallToolResult, error) {
		sent = append(sent, params)
		round := rounds[len(sent)-1]
		if round.final {
			return mcp.NewToolResultText("done"), nil
		}
		return &mcp.CallToolResult{
			Result: mcp.Result{ResultType: mcp.ResultTypeInputRequired},
			MultiRoundTripResult: mcp.MultiRoundTripResult{
				InputRequests: round.requests,
				RequestState:  round.state,
			},
		}, nil
	}

	result, err := multiRoundTrip(t.Context(), c, mcp.MultiRoundTripParams{}, send, callToolNeedsInput)
	require.NoError(t, err)
	require.Len(t, result.Content, 1)
	require.Len(t, sent, 4)

	require.Empty(t, sent[0].InputResponses)
	require.Equal(t, "s1", sent[1].RequestState)
	require.Contains(t, sent[1].InputResponses, "first")
	require.NotContains(t, sent[1].InputResponses, "second")

	require.Equal(t, "s1", sent[2].RequestState)
	require.Contains(t, sent[2].InputResponses, "first")
	require.Contains(t, sent[2].InputResponses, "second")

	require.Equal(t, "s2", sent[3].RequestState)
	require.Contains(t, sent[3].InputResponses, "third")
	require.NotContains(t, sent[3].InputResponses, "first")
	require.NotContains(t, sent[3].InputResponses, "second")
}

func TestFulfillInputRequestsKeepsSuccessfulAnswers(t *testing.T) {
	c := NewClient(nil,
		WithElicitationHandler(acceptingElicitationHandler{}),
		WithRootsHandler(retryRootsHandler{}),
	)
	requests := mcp.InputRequests{
		"elicit": mcp.NewElicitationInputRequest(mcp.ElicitationParams{Message: "confirm?"}),
		"roots":  mcp.NewRootsInputRequest(),
		"broken": mcp.InputRequest{Method: mcp.MCPMethod("unsupported")},
	}

	responses, err := c.fulfillInputRequests(t.Context(), requests)
	require.NoError(t, err)
	require.Len(t, responses, 2)
	require.Contains(t, responses, "elicit")
	require.Contains(t, responses, "roots")
	require.NotContains(t, responses, "broken")
}

func TestFulfillInputRequestsFailsOnlyWhenEveryAnswerFails(t *testing.T) {
	c := NewClient(nil)
	requests := mcp.InputRequests{
		"elicit": mcp.NewElicitationInputRequest(mcp.ElicitationParams{Message: "confirm?"}),
		"roots":  mcp.NewRootsInputRequest(),
	}

	responses, err := c.fulfillInputRequests(t.Context(), requests)
	require.Error(t, err)
	require.Nil(t, responses)
	assert.ErrorContains(t, err, "no elicitation handler configured")
	assert.ErrorContains(t, err, "no roots handler configured")
}
