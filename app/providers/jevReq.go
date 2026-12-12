package providers

import (
	"clonopher/internal/loggy"
	"context"
	"encoding/json"
	"slices"
)

func (req *JevRequest) Send(ctx context.Context) (*JevResponse, error) {
	if err := DoesSupportModel(req.Provider.Url, req.Provider.Models, req.Model); err != nil {
		return nil, err
	}

	body, err := req.Provider.retry(ctx, func(ctx context.Context) ([]byte, error) {
		return req.Provider.postJSON(ctx, req)
	})
	if err != nil {
		return nil, err
	}

	var out JevResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, loggy.New(loggy.ErrExternalApi, err)
	}

	if !out.IsValid() {
		var wrapped struct {
			Result JevResponse `json:"result"`
		}
		if err := json.Unmarshal(body, &wrapped); err != nil {
			return nil, loggy.New(loggy.ErrExternalApi, err)
		}
		out = wrapped.Result
	}

	if !out.IsValid() {
		return nil, loggy.New(loggy.ErrExternalApi, loggy.Sayf("jev response was not valid, body: <<%.300s>>", body))
	}

	return &out, nil
}

func DoesSupportModel(provider string, supportedModels []string, targetModel string) error {
	if !slices.Contains(supportedModels, targetModel) {
		return loggy.New(loggy.ErrInvalidInput,
			loggy.Sayf("provider [%v] does not contain model [%v] inside config", provider, targetModel))
	}
	return nil
}
