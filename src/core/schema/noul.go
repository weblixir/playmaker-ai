package schema

const NOUL = "predicate"

func createNoulObject(reasoning bool) map[string]any {
	properties := map[string]any{
		NOUL: map[string]any{
			"type": "boolean",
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
			NOUL,
			REASONING,
		}
	} else {
		result["required"] = []string{
			NOUL,
		}
	}

	return result
}
