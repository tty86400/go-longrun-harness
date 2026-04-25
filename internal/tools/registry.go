package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"longrunharness/internal/config"
)

type Result struct {
	OK        bool           `json:"ok"`
	Output    string         `json:"output"`
	ExitCode  int            `json:"exit_code,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	Truncated bool           `json:"truncated,omitempty"`
}

type Tool interface {
	Name() string
	Description() string
	JSONSchema() map[string]any
	Execute(ctx context.Context, args map[string]any) (Result, error)
}

type Registry struct {
	tools map[string]Tool
}

func NewRegistry(cfg config.ToolsConfig) (*Registry, error) {
	r := &Registry{
		tools: map[string]Tool{},
	}
	if cfg.Shell.Enabled {
		r.Register(NewShellExecTool(cfg.Shell))
	}
	if cfg.Files.Enabled {
		r.Register(NewFilesReadTool(cfg.Files))
		r.Register(NewFilesWriteTool(cfg.Files))
		r.Register(NewFilesAppendTool(cfg.Files))
		r.Register(NewFilesListTool(cfg.Files))
	}
	if cfg.Git.Enabled {
		r.Register(NewGitStatusTool(cfg.Git))
		r.Register(NewGitCommitTool(cfg.Git))
	}
	if cfg.Benchmark.Enabled {
		r.Register(NewBenchmarkTool(cfg.Benchmark))
	}
	return r, nil
}

func (r *Registry) Register(tool Tool) {
	if r.tools == nil {
		r.tools = map[string]Tool{}
	}
	r.tools[tool.Name()] = tool
}

func (r *Registry) Execute(ctx context.Context, name string, args map[string]any) (Result, error) {
	tool, ok := r.tools[name]
	if !ok {
		return Result{}, fmt.Errorf("unknown tool: %s", name)
	}
	return tool.Execute(ctx, args)
}

func (r *Registry) Catalog() []Tool {
	out := make([]Tool, 0, len(r.tools))
	for _, t := range r.tools {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}

func (r *Registry) CatalogJSON() string {
	type catalogItem struct {
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Schema      map[string]any `json:"json_schema"`
	}
	items := make([]catalogItem, 0, len(r.tools))
	for _, t := range r.Catalog() {
		items = append(items, catalogItem{
			Name:        t.Name(),
			Description: t.Description(),
			Schema:      t.JSONSchema(),
		})
	}
	data, _ := json.MarshalIndent(items, "", "  ")
	return string(data)
}

func getStringArg(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	if v, ok := args[key]; ok {
		return strings.TrimSpace(fmt.Sprintf("%v", v))
	}
	return ""
}

func getBoolArg(args map[string]any, key string, fallback bool) bool {
	if args == nil {
		return fallback
	}
	v, ok := args[key]
	if !ok {
		return fallback
	}
	switch typed := v.(type) {
	case bool:
		return typed
	case string:
		lower := strings.ToLower(strings.TrimSpace(typed))
		return lower == "true" || lower == "1" || lower == "yes" || lower == "y"
	default:
		return fallback
	}
}

func getIntArg(args map[string]any, key string, fallback int) int {
	if args == nil {
		return fallback
	}
	v, ok := args[key]
	if !ok {
		return fallback
	}
	switch typed := v.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case string:
		var out int
		if _, err := fmt.Sscanf(strings.TrimSpace(typed), "%d", &out); err == nil {
			return out
		}
	}
	return fallback
}
