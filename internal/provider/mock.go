package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"

	"longrunharness/internal/config"
)

type MockProvider struct {
	cfg    config.ProviderConfig
	name   string
	steps  []MockStep
	mu     sync.Mutex
	cursor int
}

type MockStep struct {
	Text string `json:"text"`
}

func NewMockProvider(cfg config.ProviderConfig) (*MockProvider, error) {
	name := cfg.Name
	if strings.TrimSpace(name) == "" {
		name = "mock"
	}
	p := &MockProvider{
		cfg:  cfg,
		name: name,
	}

	if strings.TrimSpace(cfg.ScriptFile) != "" {
		data, err := os.ReadFile(cfg.ScriptFile)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &p.steps); err != nil {
			return nil, fmt.Errorf("parse mock script: %w", err)
		}
	}

	if len(p.steps) == 0 {
		p.steps = []MockStep{
			{Text: `{"situation_assessment":"No script was configured, so the mock provider stops immediately.","updated_plan":[],"actions":[],"done":true,"final_answer":"Mock provider finished without a script."}`},
		}
	}
	return p, nil
}

func (p *MockProvider) Name() string { return p.name }

func (p *MockProvider) Generate(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	_ = ctx
	_ = req

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.cursor >= len(p.steps) {
		return ChatResponse{
			ID:   fmt.Sprintf("mock-%d", p.cursor),
			Text: `{"situation_assessment":"Mock script exhausted.","updated_plan":[],"actions":[],"done":true,"final_answer":"Mock script exhausted."}`,
		}, nil
	}

	step := p.steps[p.cursor]
	p.cursor++
	return ChatResponse{
		ID:   fmt.Sprintf("mock-%d", p.cursor),
		Text: step.Text,
	}, nil
}
