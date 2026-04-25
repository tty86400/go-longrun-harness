package tools

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"longrunharness/internal/config"
)

type ShellExecTool struct {
	cfg config.ShellToolConfig
}

func NewShellExecTool(cfg config.ShellToolConfig) *ShellExecTool {
	return &ShellExecTool{cfg: cfg}
}

func (t *ShellExecTool) Name() string { return "shell.exec" }

func (t *ShellExecTool) Description() string {
	return "Run a shell command inside the configured workspace. This is powerful but not a security sandbox."
}

func (t *ShellExecTool) JSONSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"command": map[string]any{
				"type":        "string",
				"description": "Shell command to execute.",
			},
			"timeout_seconds": map[string]any{
				"type":        "integer",
				"description": "Optional per-call timeout override.",
			},
		},
		"required": []string{"command"},
	}
}

func (t *ShellExecTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	command := getStringArg(args, "command")
	if command == "" {
		return Result{}, fmt.Errorf("missing command")
	}
	if !t.cfg.AllowUnsafe {
		for _, banned := range []string{
			"rm -rf /", "shutdown", "reboot", "poweroff", "halt", "mkfs", ":(){",
		} {
			if strings.Contains(command, banned) {
				return Result{
					OK:       false,
					ExitCode: -1,
					Output:   fmt.Sprintf("blocked command by denylist: %s", banned),
				}, nil
			}
		}
	}

	timeout := t.cfg.TimeoutDuration()
	if override := getIntArg(args, "timeout_seconds", 0); override > 0 {
		timeout = time.Duration(override) * time.Second
	}

	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(execCtx, "bash", "-lc", command)
	cmd.Dir = t.cfg.WorkingDir

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := mergeOutput(stdout.String(), stderr.String(), t.cfg.MaxOutputBytes)
	result := Result{
		OK:        err == nil,
		Output:    output.Text,
		ExitCode:  exitCodeFromError(err),
		Truncated: output.Truncated,
		Metadata: map[string]any{
			"working_dir": t.cfg.WorkingDir,
			"timeout":     timeout.String(),
			"command":     command,
		},
	}
	return result, nil
}

type outputLimitResult struct {
	Text      string
	Truncated bool
}

func mergeOutput(stdout string, stderr string, maxBytes int) outputLimitResult {
	joined := strings.TrimSpace(strings.Join([]string{
		labelIfNotEmpty("STDOUT", stdout),
		labelIfNotEmpty("STDERR", stderr),
	}, "\n\n"))
	if maxBytes <= 0 || len(joined) <= maxBytes {
		return outputLimitResult{Text: joined}
	}
	return outputLimitResult{
		Text:      joined[:maxBytes] + "\n\n[truncated]",
		Truncated: true,
	}
}

func labelIfNotEmpty(label string, text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	return label + ":\n" + text
}

func exitCodeFromError(err error) int {
	if err == nil {
		return 0
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode()
	}
	return -1
}
