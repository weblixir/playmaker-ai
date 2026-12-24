package api

import (
	"weblixir/playmaker-ai/config"
	"weblixir/playmaker-ai/core/types"

	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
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
		// TODO: need to send appropriate error response; for now, forward
		// inference engine's response to the client.
		return nil, fmt.Errorf("%v", response)
	}

	// return result
	return prepareResponse(body, decisionRequest.Mappings)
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
		LogProbs:       true,
		Temperature:    0,
		TopK:           1,
		TopLogProbs:    36,
		Messages:       messages,
		Think:          false,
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

func prepareResponse(body []byte, mappings map[string]any) (*types.DecisionResponse, error) {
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
			return nil, fmt.Errorf("error unmarshaling JSON response (%s): %w", content, err)
		}

		var data logProbContent
		if _data, err := toLogProbContent(choice.LogProbs); err != nil {
			return nil, fmt.Errorf("error unmarshaling JSON response (%s): %w", content, err)
		} else {
			data = _data
		}

		logProbs := filter(&data, mappings)
		result := map[string]any{}

		for key, answer := range parsedContent {
			if value, ok := answer.(map[string]any); ok {

				// case: choice?
				if id, ok := value[MATCH].(string); ok {
					if choice, ok := mappings[key].(map[string]string); ok {
						result[key] = map[string]any{
							CHOICE:    choice[id],
							REASONING: value[REASONING],
							LOGPROBS:  logProbs[key],
						}
					}

					// case: score?
				} else if id, ok := value[INDEX].(string); ok {
					if score, ok := mappings[key].(map[string]string); ok {
						result[key] = map[string]any{
							SCORE:     score[id],
							REASONING: value[REASONING],
							LOGPROBS:  logProbs[key],
						}
					}

					// case: noul?
				} else if id, ok := value[BOOL].(bool); ok {
					result[key] = map[string]any{
						NOUL:      id,
						REASONING: value[REASONING],
						LOGPROBS:  logProbs[key],
					}
				}
			}
		}

		contents = append(contents, result)
	}

	result := &types.DecisionResponse{
		Model:   resp.Model,
		Results: contents,
		Usage:   resp.Usage,
	}

	return result, nil
}

// Just a helper method for cleaning-up "data" and extract, from data,
// properties' that's been specified in the "logProbContent".
func toLogProbContent(data map[string]any) (logProbContent, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return logProbContent{}, err
	}
	var d logProbContent
	err = json.Unmarshal(b, &d)
	return d, err
}

func filter(data *logProbContent, mappingsContext map[string]any) map[string][]*logProbEntry {
	result := map[string][]*logProbEntry{}

	// choice, noul, and score "key" values could've been splitted into
	// multiple tokens; therefore, sanitize the data so that
	// we've the "key" values as it's received from the client.
	sanitizedData := sanitize(data, mappingsContext)

	// We might've received more tokens' logprobs than what we've
	// in the "mappings"; therefore, filter "sanitizedData" and only pick
	// the logprobs of those token, we've in our mapping so that we could
	// calculate probabilities & confidence values later.
	for choiceKey, choiceValue := range sanitizedData {
		if mappings, ok := mappingsContext[choiceKey].(map[string]string); ok {
			top := []*logProbEntry{}

			for _, currentEntry := range choiceValue.TopLogProbs {
				currentToken := strings.TrimSpace((*currentEntry).Token)
				initialToken := mappings[currentToken]

				// ignore token if it's not present in the "mappings"
				if initialToken != "" {
					top = append(top, &logProbEntry{
						Token:   initialToken,
						LogProb: (*currentEntry).LogProb,
					})
				}
			}

			choiceValue.TopLogProbs = top
			result[choiceKey] = top
		}
	}

	return result
}

func sanitize(data *logProbContent, mappings map[string]any) map[string]*logProbEntry {

	currentState := 0
	result := map[string]*logProbEntry{}
	currentKeyId := ""
	currentTokenName := ""

	contentLength := len(data.Content)
	startFrom := 0

    // skip all <think>...</think> related logprobs
	for i := 0; i < contentLength; i++ {
		dataContent := &(data.Content[i])
		currentToken := strings.TrimSpace(dataContent.Token)
		currentToken = strings.TrimLeft(currentToken, "\"")
		currentToken = strings.TrimRight(currentToken, "\"")

		if currentToken == "</think>" {
			startFrom = i + 1
			break
		}
	}

	for i := startFrom; i < contentLength; i++ {
		dataContent := &(data.Content[i])
		currentToken := strings.TrimSpace(dataContent.Token)
		currentToken = strings.TrimLeft(currentToken, "\"")
		currentToken = strings.TrimRight(currentToken, "\"")

		if currentToken == "" {
			continue
		}

		switch currentState {
		case 0:
			if currentToken != "{" {
				continue
			} else {
				currentKeyId = ""
				currentState = 1
			}

		case 1:
			if currentToken == ":" || strings.HasPrefix(currentToken, ":") {
				currentState = 2
			} else {
				currentKeyId = fmt.Sprintf("%s%s", currentKeyId, currentToken)
			}

		case 2:
			if currentToken == "{" || strings.HasSuffix(currentToken, "{") {
				continue
			} else if currentToken == ":" {
				currentState = 3
			} else {
				currentTokenName = fmt.Sprintf("%s%s", currentTokenName, currentToken)
			}

		case 3:
			_current := currentTokenName
			if !(_current == MATCH || _current == BOOL || _current == INDEX) {
				continue
			} else if currentToken == ":" {
				continue
			} else if currentToken == "}" || currentToken == "}," {
				// reset & restart
				currentState = 1
				currentTokenName = ""
				currentKeyId = ""
			} else if currentToken == "reason" {
				// skip reasoning's key & value
				j := i
				for ; j < contentLength; j++ {
					dataContent := (data.Content[i]).Token
					if !(dataContent == "}" || dataContent == "},") {
						continue
					}
				}
				i = j
			} else {
				if mapping, ok := mappings[currentKeyId].(map[string]string); ok {
					if mapping[currentToken] != "" {
						probsList := dataContent.TopLogProbs

						// sort by logprobs
						sort.Slice(probsList, func(i, j int) bool {
							return probsList[i].LogProb >= probsList[j].LogProb
						})

						logProbsList := make([]logProbEntry, len(mapping))
						logProbIdx := 0

						// pick only those which are present in the "mapping"
						for i := 0; i < len(probsList) && logProbIdx < len(mapping); i++ {
							logProb := probsList[i]
							sanitizedValue := strings.TrimSpace(logProb.Token)

							if mapping[sanitizedValue] != "" {
								logProb.Token = sanitizedValue
								logProbsList[logProbIdx] = *logProb
								logProbIdx += 1
							}
						}

						// re-sort by the tokens name
						sort.Slice(logProbsList, func(i, j int) bool {
							return logProbsList[i].Token < logProbsList[j].Token
						})

						// prepare topLogProbs list (referenced by pointer) so that
						// calling methods can use it.
						topLogProbsList := make([]*logProbEntry, len(logProbsList))
						for i := 0; i < len(logProbsList); i++ {
							topLogProbsList[i] = &logProbsList[i]
						}

						// finally
						dataContent.Token = currentToken
						dataContent.TopLogProbs = topLogProbsList
						result[currentKeyId] = dataContent
					}
				}
			}
		}
	}

	return result
}
