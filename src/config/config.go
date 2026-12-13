package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	HttpServerAddress          string
	AssistApiPath              HttpServerApiPath
	InferenceEngineApiEndpoint string
	UseDefaultLanguageModel    bool
	DefaultLanguageModel       string
	MaxDepth                   int
	SystemPrompt               string
	IncludeReasoning           bool
}

type HttpServerApiPath struct {
	Display  string
	Register string
}

var SERVER_CONFIG *Config = nil

const DEFAULT_PORT uint16 = 8090

func ServerConfig() *Config {
	if SERVER_CONFIG != nil {
		return SERVER_CONFIG
	}

	if path, err := envFilePath(); err != nil {
		log.Printf("INFO: %v\n", err)
	} else if err := loadEnv(path); err != nil {
		log.Printf("WARN: failed loading environment variables: %s - %v\n", path, err)
	}

	SERVER_CONFIG = &Config{
		HttpServerAddress: httpServerAddress(),
		AssistApiPath:     httpServerApiPath(),

		InferenceEngineApiEndpoint: inferenceServerApiEndpoint(),
		IncludeReasoning:           includeReasoning(),

		DefaultLanguageModel:    defaultLanguageModel(),
		UseDefaultLanguageModel: useDefaultLanguageModel(),
		SystemPrompt:            systemPrompt(),

		MaxDepth: maxIndentationDepth(),
	}

	return SERVER_CONFIG
}

func envFilePath() (string, error) {
	path := "./.env"

	// default location
	if _, err := os.Stat(path); err == nil {
		return path, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}

	// fallback to environment variable
	path = os.Getenv("ENV_FILE_PATH")
	if path == "" {
		return "", fmt.Errorf("No .env file found in the current directory and ENV_FILE_PATH is unset")
	}

	// validate fallback path
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("invalid ENV_FILE_PATH (%s): %w", path, err)
	}

	return path, nil
}

func httpServerAddress() string {
	serverHost := os.Getenv("HTTP_SERVER_HOST")
	if serverHost == "" {
		serverHost = "127.0.0.1"
	}

	var serverPort uint16
	value := os.Getenv("HTTP_SERVER_PORT")

	if value == "" {
		serverPort = DEFAULT_PORT
	} else if value, err := strconv.ParseInt(value, 10, 16); err == nil {
		serverPort = uint16(value)
	} else {
		serverPort = DEFAULT_PORT
	}

	return fmt.Sprintf("%s:%d", serverHost, serverPort)
}

func httpServerApiPath() HttpServerApiPath {
	apiPath := os.Getenv("HTTP_SERVER_API_PATH")

	if apiPath == "" {
		apiPath = "/v1/assist#10"
	}

	//
	// Strip any URI fragment (e.g. #10).
	// See: https://en.wikipedia.org/wiki/URI_fragment
	//
	var apiPathSanitized string
	if idx := strings.Index(apiPath, "#"); idx != -1 {
		apiPathSanitized = strings.TrimSpace(apiPath[:idx])
	} else {
		apiPathSanitized = apiPath
	}

	return HttpServerApiPath{
		Register: apiPathSanitized,
		Display:  apiPath,
	}
}

func inferenceServerApiEndpoint() string {
	apiEndpoint := os.Getenv("INFERENCE_SERVER_API_ENDPOINT")
	if apiEndpoint == "" {
		apiEndpoint = "http://localhost:1234/v1/chat/completions"
	}

	return apiEndpoint
}

func defaultLanguageModel() string {
	model := os.Getenv("LANGUAGE_MODEL")
	if model == "" {
		model = "qwen/qwen3-4b-2507"
	}

	return model
}

func useDefaultLanguageModel() bool {
	return asBool(os.Getenv("IGNORE_CLIENT_SPECIFIED_LANGUAGE_MODEL"))
}

func maxIndentationDepth() int {
	value := os.Getenv("MAX_INDENTATION_DEPTH")

	depth, err := strconv.ParseInt(value, 10 /* base */, 8 /* bits */)
	if err != nil || !(int(depth) >= 1 && int(depth) <= 5) {
		return 12 /* default max. depth */
	}

	// 1 =< depth =< 12
	return int(depth)
}

func systemPrompt() string {
	return os.Getenv("SYSTEM_PROMPT")
}

func includeReasoning() bool {
	return asBool(os.Getenv("INCLUDE_REASONING"))
}

func asBool(value string) bool {
	if value == "true" {
		return true
	}

	return false
}
