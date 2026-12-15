package schema

import (
	"weblixir/playmaker-ai/config"
	"weblixir/playmaker-ai/core/types"

	"fmt"
	"log"
	"sort"
)

var systemConfig = config.ServerConfig()
var decisionReasoningEnabled = systemConfig.IncludeReasoning

// prepare request specific JSON schema
func PrepareSchema(request *types.UserRequest, mappings map[string]any) map[string]any {
	properties := map[string]any{}
	reasoning := request.Reasoning || decisionReasoningEnabled
	required := []string{}

	for key, question := range request.Questions {
		required = append(required, key)

		var enumList []string
		var err error
		if enumList, err = prepareEnumList(mappings[key]); err != nil {
			log.Printf("ERROR: %v\n", err)
			continue
		}

		switch question.Type {
		case "choice":
			properties[key] = createChoiceObject(reasoning, enumList)
		case "noul":
			properties[key] = createNoulObject(reasoning)
		case "score":
			properties[key] = createScoreObject(reasoning, enumList)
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

func prepareEnumList(mappings any) ([]string, error) {
	if mappings, ok := mappings.(map[string]string); ok {
		choiceEnum := []string{}
		for key := range mappings {
			choiceEnum = append(choiceEnum, key)
		}

		sort.Slice(choiceEnum, func(i, j int) bool {
			return choiceEnum[i] <= choiceEnum[j]
		})

		return choiceEnum, nil
	}

	return nil, fmt.Errorf("Invalid schema mappings: %v", mappings)
}
