package schema

const CHOICE = "choice"

func createChoiceObject(reasoning bool) map[string]any {
	properties := map[string]any{
		CHOICE: map[string]any{
			"type": "string",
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
			CHOICE,
			REASONING,
		}
	} else {
		result["required"] = []string{
			CHOICE,
		}
	}

	return result
}
