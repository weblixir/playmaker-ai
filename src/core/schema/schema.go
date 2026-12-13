package schema

import (
	"weblixir/playmaker-ai/config"
	"weblixir/playmaker-ai/core/types"
)

var systemConfig = config.ServerConfig()
var decisionReasoningEnabled = systemConfig.IncludeReasoning

// prepare request specific JSON schema
func PrepareSchema(request *types.UserRequest) map[string]any {
	properties := map[string]any{}
	reasoning := request.Reasoning || decisionReasoningEnabled
	required := []string{}

	for key, question := range request.Questions {
		required = append(required, key)

		switch question.Type {
		case "choice":
			properties[key] = createChoiceObject(reasoning)
		case "noul":
			properties[key] = createNoulObject(reasoning)
		case "score":
			properties[key] = createScoreObject(reasoning)
		default:
			// TODO: handle exception case.
		}
	}

	return map[string]any{
		"type":                 "object",
		"properties":           properties,
		"required":             required,
		"additionalProperties": false,
	}
}
