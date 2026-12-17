package main

import (
	"weblixir/playmaker-ai/api"
	"weblixir/playmaker-ai/config"
	"weblixir/playmaker-ai/core/types"

	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

var serverConfig = config.ServerConfig()
var serverAddress = serverConfig.HttpServerAddress
var assistApiPath = serverConfig.AssistApiPath

func main() {
	http.HandleFunc(assistApiPath.Register, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			data, err := io.ReadAll(r.Body)
			if err != nil {
				errorCode := http.StatusInternalServerError
				sendErrorResponse(w, errorCode, "Error reading request body")
				return
			}

			request, err := parse(data)
			if err != nil {
				errorCode := http.StatusBadRequest
				sendErrorResponse(w, errorCode, "Failed to convert input value into JSON.")
				return
			}

			response, err := api.Assist(request)
			if err != nil {
				errorCode := http.StatusInternalServerError
				sendErrorResponse(w, errorCode, "Failed to process request.")
				return
			}

			w.Header().Set("Content-Type", "application/json")
			enc := json.NewEncoder(w)
			enc.SetEscapeHTML(false)
			_ = enc.Encode(response)

		default:
			errorCode := http.StatusBadRequest
			sendErrorResponse(w, errorCode, "only HTTP POST method, with 'application/json' content type, is accepted.")
		}
	})

	log.Printf("Starting server at http://%s\n", serverAddress)
	if err := http.ListenAndServe(serverAddress, nil); err != nil {
		return
	}
}

func parse(request []byte) (*types.UserRequest, error) {
	var result types.UserRequest
	if err := json.Unmarshal(request, &result); err != nil {
		return nil, fmt.Errorf("error unmarshaling JSON request: %w", err)
	}

	return &result, nil
}

func sendErrorResponse(w http.ResponseWriter, code int, details string) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":   true,
		"details": details,
	})
}
