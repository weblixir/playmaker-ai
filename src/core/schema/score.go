package schema

import (
	"fmt"
)

const BEST_MATCH = "best_match"
const SECOND_BEST_MATCH = "second_best_match"
const INDEX = "index"
const REASONING = "reasoning"

func createScoreObject(reasoning bool) map[string]any {
	matchObject := createMatchObject(reasoning)

	properties := map[string]any{
		BEST_MATCH:        matchObject,
		SECOND_BEST_MATCH: matchObject,
	}

	if reasoning {
		format := "Justification for selection of \"%s\" and \"%s\" indices"
		properties[REASONING] = map[string]any{
			"type":        "string",
			"description": fmt.Sprintf(format, BEST_MATCH, SECOND_BEST_MATCH),
		}
	}

	result := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties":           properties,
	}

	if reasoning {
		result["required"] = []string{
			BEST_MATCH,
			SECOND_BEST_MATCH,
			REASONING,
		}
	} else {
		result["required"] = []string{
			BEST_MATCH,
			SECOND_BEST_MATCH,
		}
	}

	return result
}

func createMatchObject(reasoning bool) map[string]any {
	properties := map[string]any{
		INDEX: map[string]any{
			"type":    "integer",
			"minimum": 0,
		},
	}

	if reasoning {
		properties[REASONING] = map[string]any{
			"type": "string",
		}
	}

	result := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties":           properties,
	}

	if reasoning {
		result["required"] = []string{INDEX, REASONING}
	} else {
		result["required"] = []string{INDEX}
	}

	return result
}
