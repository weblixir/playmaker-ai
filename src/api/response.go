package api

import (
	"weblixir/playmaker-ai/core/types"

	"fmt"
)

func transform(context *types.UserRequest, response *types.DecisionResponse) *types.UserResponse {
	usage := response.Usage
	completionTokens := usage.CompletionTokens
	reasoningTokens := usage.CompletionTokensDetails.ReasoningTokens
	inputTokens := usage.PromptTokens

	answers := preprereAnswers(context, response)

	return &types.UserResponse{
		Model:   response.Model,
		Answers: answers,
		Usage: types.UserResponseUsage{
			InputTokens:  inputTokens,
			OutputTokens: completionTokens + reasoningTokens,
		},
	}
}

func preprereAnswers(context *types.UserRequest, response *types.DecisionResponse) map[string]any {
	if len(response.Results) == 0 {
		return map[string]any{}
	}

	//
	// TODO: Needs more thorough test cases for it.
	//
	// NOTE: We're not running in conversational or other similar modes; therefore,
	// it's unusual that we receive more than 1 result here. For now, we assume that
	// we're having ONLY one result here.
	//
	responseResult := response.Results[0]

	results := map[string]any{}

	for name, question := range context.Questions {
		if responseValue, ok := responseResult[name].(map[string]any); ok {
			var result any
			var reasoning []string

			if value, ok := responseValue["reasoning"].(string); ok {
				reasoning = []string{value}
			}

			switch question.Type {
			case "choice":
				result = types.UserResponseChoice{
					Type:      question.Type,
					Choice:    responseValue["choice"].(string),
					Reasoning: reasoning,
					Criteria:  question.Criteria,
				}
			case "noul":
				result = types.UserResponseNoul{
					Type:      question.Type,
					Noul:      responseValue["predicate"].(bool),
					Reasoning: reasoning,
					Criteria:  question.Criteria,
				}
			case "score":
				bestMatchScore := -1
				bestMatch := responseValue["best_match"].(map[string]any)
				if _score, ok := bestMatch["index"].(float64); ok {
					bestMatchScore = int(_score)
				}

				secondBestMatchScore := -1
				secondBestMatch := responseValue["second_best_match"].(map[string]any)
				if _score, ok := secondBestMatch["index"].(float64); ok {
					secondBestMatchScore = int(_score)
				}

				var combinedReasoning []string
				if reasoning == nil {
					combinedReasoning = nil
				} else {
					combinedReasoning = []string{
						"First, " + bestMatch["reasoning"].(string),
						"Second, " + secondBestMatch["reasoning"].(string),
						"Overall, " + reasoning[0],
					}
				}

				criteria := map[string]any{}
				for key, value := range question.Criteria.([]any) {
					criteria[fmt.Sprintf("%d", key)] = value
				}

				result = types.UserResponseScore{
					Type:            question.Type,
					BestMatch:       bestMatchScore,
					SecondBestMatch: secondBestMatchScore,
					Reasoning:       combinedReasoning,
					Criteria:        criteria,
				}
			}

			results[name] = result
		}
	}

	return results
}
