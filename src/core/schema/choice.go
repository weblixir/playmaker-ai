package schema

func createChoiceObject(reasoning bool, enumList []string) map[string]any {
	properties := map[string]any{
		MATCH: map[string]any{
			"type": "string",
			"enum": enumList,
		},
	}

	if reasoning {
		properties[REASONING] = map[string]any{
			"type":        "string",
			"description": "Justify your answer.",
		}
	}

	result := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties":           properties,
	}

	if reasoning {
		result["required"] = []string{
			MATCH,
			REASONING,
		}
	} else {
		result["required"] = []string{
			MATCH,
		}
	}

	return result
}
