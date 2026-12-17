package schema

func createScoreObject(reasoning bool, enumList []string) map[string]any {
	properties := map[string]any{
		INDEX: map[string]any{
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
			INDEX,
			REASONING,
		}
	} else {
		result["required"] = []string{
			INDEX,
		}
	}

	return result
}
