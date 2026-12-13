package core

import (
	"weblixir/playmaker-ai/config"
	"weblixir/playmaker-ai/core/types"
)

var systemConfig = config.ServerConfig()
var defaultLanguageModel = systemConfig.DefaultLanguageModel
var useDefaultLanguageModel = systemConfig.UseDefaultLanguageModel
var systemPrompt = systemConfig.SystemPrompt

// core internal types
type questionHander func(string, types.Question) (map[string]any, []string)

type prepared struct {
	state     any
	data      map[string]any
	questions []string
}

type keyValuePair struct {
	key   string
	value any
}
