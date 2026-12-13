package api

import (
	"weblixir/playmaker-ai/config"
	"weblixir/playmaker-ai/core/types"

	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

var systemConfig = config.ServerConfig()
var decisionApiEndpoint = systemConfig.InferenceEngineApiEndpoint

// Make HTTP API request (to the OpenAI-compatible API endpoint) and, then,
// returns decision response.
func handle(decisionRequest *types.DecisionRequest) (*types.DecisionResponse, error) {
	// prepare request
	request, err := prepareHttpRequest(decisionRequest)
	if err != nil {
		return nil, err
	}

	// actual API call
	client := &http.Client{}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("Failed to execute HTTP request: %w", err)
	}

	// handle API response
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("Failed to read HTTP response body: %w", err)
	}

	if response.StatusCode != http.StatusOK {
		errorMessage := fmt.Errorf("API error (status %d): %s", response.StatusCode, string(body))
		return nil, errorMessage
	}

	// return result
	return prepareResponse(body)
}

func prepareHttpRequest(request *types.DecisionRequest) (*http.Request, error) {
	// HTTP request payload

	var messages []types.Message
	if request.SystemPrompt != "" {
		messages = []types.Message{
			{Role: "system", Content: request.SystemPrompt},
			{Role: "user", Content: request.UserPrompt},
		}
	} else {
		messages = []types.Message{
			{Role: "user", Content: request.UserPrompt},
		}
	}

	payload := types.HttpRequest{
		Model:          request.Model,
		ResponseFormat: prepareResponseFormat(request),
		TopK:           1,
		Messages:       messages,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// HTTP request
	result, err := http.NewRequest("POST", decisionApiEndpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	result.Header.Set("Content-Type", "application/json")
	return result, nil
}

func prepareResponseFormat(request *types.DecisionRequest) *types.ResponseFormat {
	if request.Schema == nil {
		return nil
	}

	return &types.ResponseFormat{
		Type: "json_schema",
		JSONSchema: &types.JSONSchema{
			Strict: true,
			Schema: request.Schema,
		},
	}
}

func prepareResponse(body []byte) (*types.DecisionResponse, error) {
	var resp types.HttpResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("Failed to parse HTTP response: %w", err)
	}

	contents := []map[string]any{}

	for _, choice := range resp.Choices {
		message := choice.Message

		var content string
		if message.Content != "" {
			content = message.Content
		} else {
			content = message.ReasoningContent
		}

		var parsedContent map[string]any
		if err := json.Unmarshal([]byte(content), &parsedContent); err != nil {
			return nil, fmt.Errorf("Error unmarshaling JSON response (%s): %w", content, err)
		}

		contents = append(contents, parsedContent)
	}

	result := &types.DecisionResponse{
		Model:   resp.Model,
		Results: contents,
		Usage:   resp.Usage,
	}

	return result, nil
}
