package harness

import (
	"context"
	"encoding/json"
	"fmt"

	"longrunharness/internal/config"
	"longrunharness/internal/provider"
)

func callJSON[T any](ctx context.Context, p provider.Provider, cfg config.ProviderConfig, messages []provider.Message) (T, string, error) {
	var zero T
	resp, err := p.Generate(ctx, provider.ChatRequest{
		Messages:        messages,
		Temperature:     cfg.Temperature,
		MaxOutputTokens: cfg.MaxOutputTokens,
		ForceJSON:       true,
	})
	if err != nil {
		return zero, "", err
	}

	parsed, err := parseJSONInto[T](resp.Text)
	if err == nil {
		return parsed, resp.Text, nil
	}

	repairedResp, repairErr := p.Generate(ctx, provider.ChatRequest{
		Messages: []provider.Message{
			{Role: "system", Content: "You repair malformed structured output into valid JSON."},
			{Role: "user", Content: buildJSONRepairMessages(resp.Text)},
		},
		Temperature:     0,
		MaxOutputTokens: cfg.MaxOutputTokens,
		ForceJSON:       true,
	})
	if repairErr != nil {
		return zero, resp.Text, fmt.Errorf("parse response: %v; repair failed: %w", err, repairErr)
	}

	repairedParsed, repairedErr := parseJSONInto[T](repairedResp.Text)
	if repairedErr != nil {
		return zero, resp.Text, fmt.Errorf("parse response: %v; parse repaired response: %w", err, repairedErr)
	}
	return repairedParsed, repairedResp.Text, nil
}

func parseJSONInto[T any](text string) (T, error) {
	var out T
	raw, err := extractJSONObject(text)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return out, err
	}
	return out, nil
}
