# Weblixir Playmaker

## Introduction

Weblixir Playmaker, similar to Jev and other dedicated AI Decision models, is a structured AI decision service: the orchestrator behind every agent’s next move. Unlike dedicated models, however, it works out-of-the-box with many modern open-weight LLMs.

Weblixir Playmaker’s core value is plug-and-play compatibility with your existing, trusted LLMs while delivering most of the benefits of a dedicated AI Decision model. While it supports newer and more powerful models, it also works effectively with any recent open LLM capable of basic reasoning (e.g., `google/gemma-3-4b`, `qwen/qwen3-4b`). 

You can self-host it at zero privacy cost: no dedicated model is required, no fine-tuning of your model is needed, and it integrates directly with your existing OpenAI API-compatible LLM endpoints. Yes, it’s that simple!

## Features

- **Multi-question support**: Handles choice, predicates, and score question types in a single request.
- **Configurable inference endpoint**: Pluggable backend — works with any OpenAI-compatible API (e.g., vLLM, llama.cpp, LM Studio, Ollama)
- **Reasoning mode**: Optional chain-of-thought reasoning output from the decision model.

## Quick Start

```bash
go run main.go
# Server listens on http://127.0.0.1:8090/v1/assist#10 by default
```

## API Usage

### Endpoint

```
POST /v1/assist#10
Content-Type: application/json
```

### Request Body

```json
{
  "model": "qwen/qwen3-4b-2507",
  "state": "This product, unlike Jev, was sadly under-promoted but proved to be ...",
  "questions": {
    "sentiment": {
      "type": "choice",
      "instructions": "What is the overall sentiment of this product review?",
      "criteria": {
        "negative": "An overall unfavorable opinion of the product",
        "positive": "An overall favorable opinion of the product"
      }
    }
  },
  "reasoning": true
}
```

### Response Body

```json
{
  "model": "qwen/qwen3-4b-2507",
  "answers": {
    "sentiment": {
      "type": "choice",
      "choice": "positive",
      "reasoning": "The review uses strongly positive language such as ..., confirming an overall positive sentiment."
    }
  },
  "usage": {
    "input_tokens":220,
    "output_tokens":73
  }
}
```

## Question Types

| Type | Description |
|---|---|
| `choice` | An unordered list of items |
| `noul` | `true`, `false` |
| `score` | An ordered list of items |

## Configuration

All settings are controlled via environment variables (or a `.env` file). Default values:

| Variable | Default Value | Description |
|---|---|---|
| `HTTP_SERVER_HOST` | `127.0.0.1` | Server bind address |
| `HTTP_SERVER_PORT` | `8090` | Server port |
| `HTTP_SERVER_API_PATH` | `/v1/assist#10` | Playmaker's default API endpoint |
| `INFERENCE_SERVER_API_ENDPOINT` | `http://localhost:9931/v1/chat/completions` | OpenAI API-compatible LLM endpoints |
| `LANGUAGE_MODEL` | `qwen/qwen3-4b-2507` | Default language model |
| `SYSTEM_PROMPT` | *(empty)* | Custom system prompt |

See: [.env-example](.env-example) for more details.

## License

Weblixir Playmaker is available as open source under the terms of the [Apache License 2.0](./LICENSE).

See [LICENSE](./LICENSE) and [NOTICE](./NOTICE) for details.
