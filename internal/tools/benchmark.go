package tools

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"time"

	"longrunharness/internal/config"
)

type BenchmarkTool struct {
	cfg config.BenchmarkToolConfig
}

func NewBenchmarkTool(cfg config.BenchmarkToolConfig) *BenchmarkTool {
	return &BenchmarkTool{cfg: cfg}
}

func (t *BenchmarkTool) Name() string { return "benchmark.run" }

func (t *BenchmarkTool) Description() string {
	return "Run the configured benchmark command, or an explicit command override."
}

func (t *BenchmarkTool) JSONSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"command": map[string]any{
				"type":        "string",
				"description": "Optional override command. If omitted, the configured default command is used.",
			},
			"timeout_seconds": map[string]any{
				"type":        "integer",
				"description": "Optional override timeout.",
			},
		},
	}
}

func (t *BenchmarkTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	command := getStringArg(args, "command")
	if command == "" {
		command = t.cfg.DefaultCommand
	}
	if command == "" {
		return Result{}, fmt.Errorf("benchmark command is empty")
	}

	timeout := t.cfg.TimeoutDuration()
	if override := getIntArg(args, "timeout_seconds", 0); override > 0 {
		timeout = time.Duration(override) * time.Second
	}

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, "bash", "-lc", command)
	cmd.Dir = t.cfg.WorkingDir

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	out := mergeOutput(stdout.String(), stderr.String(), t.cfg.MaxOutputBytes)
	return Result{
		OK:        err == nil,
		ExitCode:  exitCodeFromError(err),
		Output:    out.Text,
		Truncated: out.Truncated,
		Metadata: map[string]any{
			"working_dir": t.cfg.WorkingDir,
			"timeout":     timeout.String(),
			"command":     command,
		},
	}, nil
}
