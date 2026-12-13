package types

// UserRequest: user request received from the client.
type UserRequest struct {
	Model      string              `json:"model"`
	State      any                 `json:"state"`
	Questions  map[string]Question `json:"questions"`
	Reasoning  bool                `json:"reasoning"`
	SourceText string
}

type Question struct {
	Type         string `json:"type"`         // string
	Instructions any    `json:"instructions"` // string or object (map)
	Criteria     any    `json:"criteria"`     // handled by custom unmarshaler
}

// UserResponse: ...
type UserResponse struct {
	Model   string            `json:"model"`
	Answers map[string]any    `json:"answers"`
	Usage   UserResponseUsage `json:"usage"`
}

type UserResponseChoice struct {
	Type      string   `json:"type"`
	Choice    string   `json:"choice"`
	Reasoning []string `json:"rationale,omitempty"`
	Criteria  any      `json:"criteria,omitempty"`
}

type UserResponseNoul struct {
	Type      string   `json:"type"`
	Noul      bool     `json:"noul"`
	Reasoning []string `json:"rationale,omitempty"`
	Criteria  any      `json:"criteria,omitempty"`
}

type UserResponseScore struct {
	Type            string   `json:"type"`
	BestMatch       int      `json:"best_match"`
	SecondBestMatch int      `json:"second_best_match"`
	Reasoning       []string `json:"rationale,omitempty"`
	Criteria        any      `json:"criteria,omitempty"`
}

type UserResponseUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// DecisionRequest: data that will be used for _preparing_ an HTTP request
// to the decision model.
type DecisionRequest struct {
	Model        string
	SystemPrompt string
	UserPrompt   string
	Schema       map[string]any
}

// DecisionResponse: ...
type DecisionResponse struct {
	Model   string
	Results []map[string]any
	Usage   ResponseUsage
}

// HttpRequest: OpenAI-compatible API request payload
type HttpRequest struct {
	Model            string          `json:"model"`
	Messages         []Message       `json:"messages"`
	ResponseFormat   *ResponseFormat `json:"response_format,omitempty"`
	MaxTokens        int             `json:"max_tokens,omitempty"`
	Stream           bool            `json:"stream,omitempty"`
	Stop             string          `json:"stop,omitempty"`
	Temperature      float32         `json:"temperature,omitempty"`
	TopK             int             `json:"top_k,omitempty"`
	TopP             float32         `json:"top_p,omitempty"`
	MinP             float32         `json:"min_p,omitempty"`
	FrequencyPenalty float32         `json:"frequency_penalty,omitempty"`
	RepeatPenalty    float32         `json:"repeat_penalty,omitempty"`
	PresencePenalty  float32         `json:"presence_penalty,omitempty"`
	Seed             int             `json:"seed,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ResponseFormat struct {
	Name       string      `json:"name"`
	Type       string      `json:"type"`
	JSONSchema *JSONSchema `json:"json_schema"`
}

type JSONSchema struct {
	Strict bool           `json:"strict"`
	Schema map[string]any `json:"schema"`
}

// HttpResponse: resopnse received from an OpenAI-compatible API endpoint
type HttpResponse struct {
	Model   string           `json:"model"`
	Choices []ResponseChoice `json:"choices"`
	Usage   ResponseUsage    `json:"usage"`
}

type ResponseChoice struct {
	Message ResponseMessage `json:"message"`
}

type ResponseMessage struct {
	Content          string `json:"content"`
	ReasoningContent string `json:"reasoning_content,omitempty"`
}

type ResponseUsage struct {
	PromptTokens            int                     `json:"prompt_tokens"`
	CompletionTokens        int                     `json:"completion_tokens"`
	TotalTokens             int                     `json:"total_tokens"`
	CompletionTokensDetails CompletionTokensDetails `json:"completion_tokens_details"`
}

type CompletionTokensDetails struct {
	ReasoningTokens int `json:"reasoning_tokens"`
}
