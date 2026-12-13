package api

import (
	"weblixir/playmaker-ai/core"
	"weblixir/playmaker-ai/core/types"
)

func Assist(_request *types.UserRequest) (*types.UserResponse, error) {
	request, err := core.PrepareDecisionRequest(_request)
	if err != nil {
		return nil, err
	}

	response, err := handle(request)
	if err != nil {
		return nil, err
	}

	return transform(_request, response), nil
}
