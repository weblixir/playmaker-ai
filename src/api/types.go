package api

type logProbContent struct {
	Content []logProbEntry `json:"content"`
}

type logProbEntry struct {
	Token       string          `json:"token"`
	LogProb     float64         `json:"logprob"`
	TopLogProbs []*logProbEntry `json:"top_logprobs,omitempty"`
}
