# Playmaker AI

  > **Notes**: This project is not aiming at matching any specific AI decision model feature-for-feature. It's about bringing that DX and API (Jev like) to vanilla open-weight AI models -- as many as possible.

## Introduction

Playmaker AI, similar to Jev and other dedicated AI Decision models, is a structured AI decision service: an _assist_ engine behind your AI agent’s next move. Unlike dedicated models, however, it works out-of-the-box with many modern open-weight AI models.

Playmaker AI’s core value is plug-and-play compatibility with your existing, trusted AI model while delivering most of the benefits of a dedicated AI Decision model. While it supports newer and more powerful models, it also works effectively with any recent open-weight AI models capable of basic reasoning (e.g., `google/gemma-4-e4b`, `qwen/qwen3.5-9b`, etc.) 

You can self-host it at zero privacy cost: no dedicated model is required, no fine-tuning of your model is needed, and it integrates directly with your existing OpenAI-compatible API endpoints. Yes, it’s that simple!

## Features

### Current Status

- **Multi-question support**: Handles `choice`, `noul`, and `score` question types in a `single` request.
- **Configurable inference endpoint**: Pluggable backend — works with any OpenAI-compatible API (e.g., llama.cpp, vLLM, LM Studio, etc.)
- **Reasoning mode**: Optional `rationale` for AI model's judgement, made against the question being asked.

### Future Work

  > **Important:** Please note that we'll work on these tasks as capacity allows, since we have other projects running in parallel.

- More thorough testing.
- Proper documentation as currently there's none at the moment (current `README.md` doesn't count).
- Performance improvement
    - Note: First version has really been mostly about validating the main idea: use vanilla AI models in place of dedicated AI decision models with reasonable performance.
- Client SDKs??

### Out-of-Scope

- Image, Audio, etc. support (atleast for now; can't say anything about the future.) 

## Prerequisites

- A running OpenAI-compatible inference server (llama.cpp, vLLM, LM Studio, Ollama, etc.)
- The model you intend to serve must be available on that server.

## Quick Start

```bash
# Build project
go build -C src/ -o ../build/

# Copy `.env-template` as `.env` file
cp .env-template .env

export LLAMA_SERVER_PORT=8080

# For dev purposes, let's use llama.cpp server with "Qwen3.5-9B" as our AI decision model.
# Note: experiment and tune the server parameters' value as needed.
llama-server \
  --port $LLAMA_SERVER_PORT \
  --hf-repo unsloth/Qwen3.5-9B-GGUF:UD-Q4_K_XL \
  --gpu-layers 4 \
  --ctx-size 16384 \
  --temp 0.65 \
  --top-k 1 \
  --chat-template-kwargs '{"enable_thinking":false}'

export INFERENCE_SERVER_API_ENDPOINT="http://localhost:$LLAMA_SERVER_PORT/v1/chat/completions"

# Review `.env` file and make any changes that is needed. 
./build/playmaker-ai 
# 2026/12/12 08:35:49 Starting server at http://127.0.0.1:8010 <-- commented out `./build/playmaker-ai` output
```

## Usage

### REST API Call

### 1. Choice

**a) Request - `reasoning`: `false`**

```bash
curl -X POST 'http://127.0.0.1:8010/v1/assist#10' \
  --header 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "model": "qwen/qwen3.5-9b",
  "state": "The AI solution, unlike Jev's, was sadly under-promoted, yet it still delivered strong results.",
  "questions": {
    "sentiment": {
      "type": "choice",
      "instructions": "What is the overall sentiment of this review?",
      "criteria": {
        "negative": "An overall unfavorable opinion",
        "positive": "An overall favorable opinion"
      }
    }
  },
  "reasoning": false
}
JSON
```

**a) Response (Prettified)**

```json
{
  "model": "unsloth/Qwen3.5-9B-GGUF:UD-Q4_K_XL",
  "answers": {
    "sentiment": {
      "type": "choice",
      "choice": "positive",
      "confidence": 0.05,
      "probabilities": {
        "negative": 0.48,
        "positive": 0.52
      }
    }
  },
  "usage": {
    "input_tokens": 113,
    "output_tokens": 11
  }
}
```

**b) Request - `reasoning`: `true`**

```bash
curl -X POST 'http://127.0.0.1:8010/v1/assist#10' \
  --header 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "model": "qwen/qwen3.5-9b",
  "state": "The AI solution, unlike Jev's, was sadly under-promoted, yet it still delivered strong results.",
  "questions": {
    "sentiment": {
      "type": "choice",
      "instructions": "What is the overall sentiment of this review?",
      "criteria": {
        "negative": "An overall unfavorable opinion",
        "positive": "An overall favorable opinion"
      }
    }
  },
  "reasoning": true
}
JSON
```

**b) Response (Prettified)**

```json
{
  "model": "unsloth/Qwen3.5-9B-GGUF:UD-Q4_K_XL",
  "answers": {
    "sentiment": {
      "type": "choice",
      "choice": "positive",
      "confidence": 0.6,
      "probabilities": {
        "negative": 0.2,
        "positive": 0.8
      },
      "rationale": [
        "The phrase 'delivered strong results' indicates a positive outcome, which aligns with the definition of 'An overall favorable opinion' despite the criticism regarding under-promotion."
      ]
    }
  },
  "usage": {
    "input_tokens": 113,
    "output_tokens": 51
  }
}
```

### 2. Noul

**a) Request**

```bash
curl -X POST 'http://127.0.0.1:8010/v1/assist#10' \
  --header 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "model": "qwen/qwen3.5-9b",
  "state": "The vendor raised the price by 12% this quarter.",
  "questions": {
    "is_escalation": {
      "type": "noul",
      "instructions": "Does this requires immediate customer outreach?"
    }
  },
  "reasoning": true
}
JSON
```

**a) Response (Prettified)**

```json
{
  "model": "unsloth/Qwen3.5-9B-GGUF:UD-Q4_K_XL",
  "answers": {
    "is_escalation": {
      "type": "noul",
      "noul": 0.19,
      "rationale": [
        "A 12% price increase is a standard business adjustment and does not inherently constitute an emergency requiring immediate customer outreach."
      ]
    }
  },
  "usage": {
    "input_tokens": 105,
    "output_tokens": 49
  }
}
```

### 3. Score

**a) Request**

```bash
curl -X POST 'http://127.0.0.1:8010/v1/assist#10' \
  --header 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "state": "A navy blazer over a plain white T-shirt, dark jeans, and clean leather loafers. No tie.",
  "model": "qwen/qwen3.5-9b",
  "questions": {
    "formality_level": {
      "type": "score",
      "instructions": "How formal is this outfit based on the description?",
      "criteria": [
        "gym clothes",
        "casual",
        "business casual",
        "formal",
        "black tie"
      ]
    }
  },
  "reasoning": true
}
JSON
```

**a) Response (Prettified)**

```json
{
  "model": "unsloth/Qwen3.5-9B-GGUF:UD-Q4_K_XL",
  "answers": {
    "formality_level": {
      "type": "score",
      "score": 2,
      "confidence": 0.76,
      "legend": {
        "0": "gym clothes",
        "1": "casual",
        "2": "business casual",
        "3": "formal",
        "4": "black tie"
      },
      "probabilities": {
        "0": 0.02,
        "1": 0.19,
        "2": 0.73,
        "3": 0.05,
        "4": 0.01
      },
      "rationale": [
        "The outfit combines a navy blazer (business casual staple) with a plain white T-shirt and dark jeans (casual elements). The absence of a tie and the use of jeans prevent it from reaching 'business casual' in a strict corporate sense, but the blazer elevates it above 'casual' or 'gym clothes'. This mix is characteristic of 'business casual' in modern, relaxed contexts."
      ]
    }
  },
  "usage": {
    "input_tokens": 129,
    "output_tokens": 114
  }
}
```

## Configuration

All settings are controlled via environment variables (or a `.env` file). Default values:

| Variable | Default Value | Description |
|---|---|---|
| `HTTP_SERVER_HOST` | `127.0.0.1` | Server bind address |
| `HTTP_SERVER_PORT` | `8010` | Server port |
| `HTTP_SERVER_API_PATH` | `/v1/assist#10` | Playmaker's API endpoint |
| `INFERENCE_SERVER_API_ENDPOINT` | `http://localhost:9931/v1/chat/completions` | OpenAI-compatible API endpoints |
| `LANGUAGE_MODEL` | `qwen/qwen3.5-9b` | Default language model |
| `SYSTEM_PROMPT` | *(empty)* | Custom system prompt |

See: [.env-template](.env-template) for more details.

## License

Playmaker AI is a product of [Weblixir Lab](https://github.com/weblixir) that has been made available as open source under the terms of the [Apache License 2.0](./LICENSE).

See [LICENSE](./LICENSE) and [NOTICE](./NOTICE) for details.
