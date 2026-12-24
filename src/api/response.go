package api

import (
	"weblixir/playmaker-ai/core/types"

	"math"
	"slices"
	"sort"
	"strconv"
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
	// NOTE: We're not running in conversational or other similar modes;
	// therefore, it's unusual that we receive more than 1 result here. For now,
	// we assume that we're having ONLY one result here.
	//
	responseResult := response.Results[0]

	results := map[string]any{}

	for name, question := range context.Questions {
		if responseValue, ok := responseResult[name].(map[string]any); ok {
			var result any
			var reasoning []string

			if value, ok := responseValue[REASONING].(string); ok {
				reasoning = []string{value}
			}

			probabilities := map[string]float64{}
			confidence := float64(0)

			if logProbs, ok := responseValue[LOGPROBS].([]*logProbEntry); ok {
				stats := calculateStatistics(question.Type, logProbs)
				if value, ok := stats["probabilities"].(map[string]float64); ok {
					_tmp := map[string]float64{}

					for k, v := range value {
						_tmp[k] = formatValue(v)
					}

					probabilities = _tmp
				}
				if value, ok := stats["confidence"].(float64); ok {
					confidence = formatValue(value)
				}
			}

			switch question.Type {
			case CHOICE:
				result = types.UserResponseChoice{
					Type:          question.Type,
					Choice:        responseValue[CHOICE].(string),
					Confidence:    confidence,
					Probabilities: probabilities,
					Reasoning:     reasoning,
				}

			case NOUL:
				result = types.UserResponseNoul{
					Type:      question.Type,
					Noul:      probabilities["true"],
					Reasoning: reasoning,
				}

			case SCORE:
				score := -1
				if _score, ok := responseValue[SCORE].(string); ok {
					if intValue, err := strconv.Atoi(_score); err != nil {
						continue
					} else {
						score = intValue
					}
				}

				legend := map[int]any{}
				i := 0
				for _, _v := range question.Criteria.([]any) {
					legend[i] = _v
					i += 1
				}

				result = types.UserResponseScore{
					Type:          question.Type,
					Score:         score,
					Confidence:    confidence,
					Legend:        legend,
					Probabilities: probabilities,
					Reasoning:     reasoning,
				}
			}

			results[name] = result
		}
	}

	return results
}

func calculateStatistics(questionType string, answer []*logProbEntry) map[string]any {
	if len(answer) == 0 {
		return map[string]any{}
	}

	switch questionType {
	case CHOICE:
		return calculateChoiceStats(answer)
	case NOUL:
		return calculateNoulStats(answer)
	case SCORE:
		return calculateScoreStats(answer)
	default:
		// TODO: handle non-supported question type; for now, just return
		// an empty response.
		return map[string]any{}
	}
}

// Jev-style probabilities and confidence calculation
func calculateChoiceStats(answer []*logProbEntry) map[string]any {
	candidates := []string{}
	topLogProbs := []float64{}

	for _, value := range answer {
		candidates = append(candidates, value.Token)
		topLogProbs = append(topLogProbs, value.LogProb)
	}

	// softmax
	max_lp := slices.Max(topLogProbs)

	exps := []float64{}
	for _, lp := range topLogProbs {
		exps = append(exps, math.Exp(lp-max_lp))
	}

	var candidateSum float64
	for _, exp := range exps {
		candidateSum += exp
	}

	probabilities := []float64{}
	for _, exp := range exps {
		probabilities = append(probabilities, exp/candidateSum)
	}

	// confidence
	n := len(candidates)
	var confidence float64
	if n < 2 {
		confidence = 1.0
	} else {
		invN := 1.0 / float64(n)
		confidence = (slices.Max(probabilities) - invN) / (1 - invN)
	}

	probabilitiesAnswer := map[string]float64{}
	for idx, candidate := range candidates {
		probabilitiesAnswer[candidate] = probabilities[idx]
	}

	// result
	return map[string]any{
		"probabilities": probabilitiesAnswer,
		"confidence":    confidence,
	}
}

// Noul: Jev-style probabilities and confidence calculation
func calculateNoulStats(answer []*logProbEntry) map[string]any {
	if len(answer) < 2 {
		return map[string]any{
			"true": float64(0.5),
		}
	}

	sort.Slice(answer, func(i, j int) bool {
		return answer[i].LogProb >= answer[j].LogProb
	})

	topLogProbs := []float64{answer[0].LogProb, answer[1].LogProb}

	// softmax
	max_lp := slices.Max(topLogProbs)

	exps := []float64{}
	for _, lp := range topLogProbs {
		exps = append(exps, math.Exp(lp-max_lp))
	}

	var candidateSum float64
	for _, exp := range exps {
		candidateSum += exp
	}

	probabilities := []float64{}
	for _, exp := range exps {
		probabilities = append(probabilities, exp/candidateSum)
	}

	_probabilities := map[string]float64{}
	_probabilities[answer[0].Token] = probabilities[0]
	_probabilities[answer[1].Token] = probabilities[1]

	return map[string]any{
		"probabilities": _probabilities,
	}
}

// Score: Jev-style probabilities and confidence calculation
func calculateScoreStats(answer []*logProbEntry) map[string]any {
	candidates := []string{}
	topLogProbs := []float64{}

	for _, value := range answer {
		candidates = append(candidates, value.Token)
		topLogProbs = append(topLogProbs, value.LogProb)
	}

	if len(topLogProbs) == 0 {
		return map[string]any{}
	}

	// softmax (identical to Choice)
	maxLP := slices.Max(topLogProbs)
	exps := make([]float64, len(topLogProbs))
	var sum float64
	for i, lp := range topLogProbs {
		exps[i] = math.Exp(lp - maxLP)
		sum += exps[i]
	}
	probabilities := make([]float64, len(exps))
	for i, e := range exps {
		probabilities[i] = e / sum
	}

	// score confidence: distance-weighted spread vs. uniform MAD
	n := len(candidates)
	confidence := 1.0
	if n > 1 {
		m := 0 // most likely level (first argmax)
		for i, p := range probabilities {
			if p > probabilities[m] {
				m = i
			}
		}

		spread := 0.0
		for i, p := range probabilities {
			spread += p * math.Abs(float64(i-m))
		}

		madUnif := 0.0
		for i := range n {
			madUnif += math.Abs(float64(i) - float64(n-1)/2.0)
		}
		madUnif /= float64(n)

		confidence = math.Max(0, 1-spread/madUnif)
	}

	probabilitiesAnswer := make(map[string]float64, n)
	for i, c := range candidates {
		probabilitiesAnswer[c] = probabilities[i]
	}

	return map[string]any{
		"probabilities": probabilitiesAnswer,
		"confidence":    confidence,
	}
}

func formatValue(value float64) float64 {
	return math.Round(value*100) / float64(100)
}
