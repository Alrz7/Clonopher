package providers

import "context"

func (r *LlmRequest) SendTo(ctx context.Context, model string) (*string, error) {
	r.Model = model
	if err := DoesSupportModel(r.Provider.Url, r.Provider.Models, r.Model); err != nil {
		return nil, err
	}

	body, err := r.Provider.retry(ctx, func(ctx context.Context) ([]byte, error) {
		return r.Provider.postJSON(ctx, r)
	})
	if err != nil {
		return nil, err
	}

	res := string(body)
	return &res, nil
}
