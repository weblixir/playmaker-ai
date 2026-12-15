package schema

func createNoulObject(reasoning bool) map[string]any {
	properties := map[string]any{
		BOOL: map[string]any{
			"type": "boolean",
			"enum": []bool{true, false},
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
			BOOL,
			REASONING,
		}
	} else {
		result["required"] = []string{
			BOOL,
		}
	}

	return result
}
