package core

import (
	"weblixir/playmaker-ai/core/schema"
	"weblixir/playmaker-ai/core/types"

	"log"
	"maps"
	"slices"
	"strings"
)

func PrepareDecisionRequest(request *types.UserRequest) (*types.DecisionRequest, error) {
	var prompt string
	var mappings map[string]any
	if _prompt, _mappings, err := handle(request); err != nil {
		return nil, err
	} else {
		mappings = _mappings
		prompt = _prompt
	}

	var model string
	if useDefaultLanguageModel || request.Model == "" {
		log.Printf("INFO: using default decision model: %s\n", defaultLanguageModel)
		model = defaultLanguageModel
	} else {
		model = request.Model
	}

	schema := schema.PrepareSchema(request, mappings)

	result := &types.DecisionRequest{
		Model:        model,
		SystemPrompt: systemPrompt,
		UserPrompt:   prompt,
		Schema:       schema,
		Mappings:     mappings,
	}

	return result, nil
}

func handle(req *types.UserRequest) (string, map[string]any, error) {
	prepared := prepare(req)
	mappings := map[string]any{}

	payload := make(map[string]any, len(prepared.data)+1)
	for key, value := range prepared.data {
		if mapping, ok := value.(contextMapping); ok {
			payload[key] = mapping.context
			mappings[key] = mapping.mapping
		}
	}
	payload["state"] = prepared.state

	data, err := marshal(payload)
	if err != nil {
		return "", nil, err
	}

	var builder strings.Builder
	builder.WriteString("# CONTEXT\n\n")
	builder.WriteString("```json\n")
	builder.Write(data)
	builder.WriteString("\n```\n\n")
	builder.WriteString("# QUESTIONS\n\n")
	builder.WriteString(strings.Join(prepared.questions, "\n"))
	builder.WriteString("\n\n# TASK\n\n")
	builder.WriteString("Based on the information given in the `state`, answer the aforementioned QUESTIONS.")

	return builder.String(), mappings, nil
}

func prepare(req *types.UserRequest) prepared {
	questions := req.Questions
	data := make(map[string]any, len(questions))
	questionList := []string{}

	for _, key := range slices.Sorted(maps.Keys(questions)) {
		question := questions[key]

		questionHandler, ok := handlers[question.Type]
		if !ok {
			questionHandler = unknown
		}

		ctx, lines := questionHandler(key, question)
		data[key] = mapContextKeys(ctx, question.Type == "noul")
		questionList = append(questionList, lines...)
	}

	return prepared{
		state:     req.State,
		data:      data,
		questions: questionList,
	}
}

type contextMapping struct {
	context map[string]any
	mapping map[string]string
}

var LETTERS = []string{
	"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z", "0", "1", "2", "3", "4", "5", "6", "7", "8", "9",
}

func mapContextKeys(originalContext map[string]any, isNoul bool) contextMapping {

	if isNoul {
		// no mapping for noul
		return contextMapping{
			context: originalContext,
			mapping: map[string]string{
				"true":  "true",
				"false": "false",
			},
		}
	}

	context := map[string]any{}
	mapping := map[string]string{}

	if options, ok := originalContext["options"].(map[string]any); ok {
		counter := 0
		for key, value := range options {
			currentLetter := LETTERS[counter]
			context[currentLetter] = value
			mapping[currentLetter] = key
			counter += 1
		}
	}

	return contextMapping{
		context: context,
		mapping: mapping,
	}
}

// dispatches based on the question type
var handlers = map[string]questionHander{
	"choice": choice,
	"noul":   noul,
	"score":  score,
}

// question handler: choice
func choice(key string, q types.Question) (map[string]any, []string) {
	meta, lines := instructions(key, q.Instructions)
	return newContext(meta, or(q.Criteria, map[string]any{})), lines
}

// question handler: noul
func noul(key string, q types.Question) (map[string]any, []string) {
	meta, lines := instructions(key, q.Instructions)
	contextual := map[string]any{
		"true":  "Contextual",
		"false": "Contextual",
	}

	return newContext(meta, or(q.Criteria, contextual)), lines
}

// question handler: score
func score(key string, q types.Question) (map[string]any, []string) {
	meta, lines := instructions(key, q.Instructions)

	criteria := map[string]any{}
	if pairs, ok := objectPairs(q.Criteria); ok {
		for _, p := range pairs {
			criteria[p.key] = p.value
		}
	}
	return newContext(meta, criteria), lines
}

// question handler: unknown (everything else, at the moment)
func unknown(key string, _ types.Question) (map[string]any, []string) {
	return map[string]any{}, nil
}

func instructions(key string, in any) (map[string]any, []string) {
	if s, ok := in.(string); ok {
		return nil, []string{line(key, s)}
	}
	if in == nil {
		return nil, nil
	}

	pairs, ok := objectPairs(in)
	if !ok {
		return nil, []string{line(key, "WIP ...")}
	}

	var meta map[string]any
	var lines []string
	for _, p := range pairs {
		if p.key == "question" {
			lines = append(lines, line(key, scalar(p.value)))
			continue
		}

		if meta == nil {
			meta = map[string]any{}
		}

		meta[p.key] = p.value
	}
	return meta, lines
}

func newContext(meta map[string]any, answer any) map[string]any {
	out := map[string]any{
		"options": answer,
	}

	if meta != nil {
		out["meta"] = omitNulls(meta)
	}
	return out
}
