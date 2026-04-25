package tools

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"

	"longrunharness/internal/config"
)

type GitStatusTool struct{ cfg config.GitToolConfig }
type GitCommitTool struct{ cfg config.GitToolConfig }

func NewGitStatusTool(cfg config.GitToolConfig) *GitStatusTool { return &GitStatusTool{cfg: cfg} }
func NewGitCommitTool(cfg config.GitToolConfig) *GitCommitTool { return &GitCommitTool{cfg: cfg} }

func (t *GitStatusTool) Name() string { return "git.status" }
func (t *GitCommitTool) Name() string { return "git.commit" }

func (t *GitStatusTool) Description() string {
	return "Run git status --short --branch in the workspace."
}
func (t *GitCommitTool) Description() string {
	return "Run git add -A && git commit -m <message> in the workspace."
}

func (t *GitStatusTool) JSONSchema() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{},
	}
}
func (t *GitCommitTool) JSONSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"message": map[string]any{"type": "string"},
		},
		"required": []string{"message"},
	}
}

func (t *GitStatusTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	_ = args
	out, err := runGit(ctx, t.cfg.WorkingDir, "status", "--short", "--branch")
	return Result{
		OK:       err == nil,
		ExitCode: exitCodeFromError(err),
		Output:   out,
		Metadata: map[string]any{"working_dir": t.cfg.WorkingDir},
	}, nil
}

func (t *GitCommitTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	message := getStringArg(args, "message")
	if message == "" {
		return Result{}, fmt.Errorf("missing message")
	}
	addOut, addErr := runGit(ctx, t.cfg.WorkingDir, "add", "-A")
	if addErr != nil {
		return Result{
			OK:       false,
			ExitCode: exitCodeFromError(addErr),
			Output:   addOut,
			Metadata: map[string]any{"working_dir": t.cfg.WorkingDir},
		}, nil
	}
	commitOut, commitErr := runGit(ctx, t.cfg.WorkingDir, "commit", "-m", message)
	output := addOut
	if output != "" && commitOut != "" {
		output += "\n\n"
	}
	output += commitOut
	return Result{
		OK:       commitErr == nil,
		ExitCode: exitCodeFromError(commitErr),
		Output:   output,
		Metadata: map[string]any{"working_dir": t.cfg.WorkingDir},
	}, nil
}

func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	output := stdout.String()
	if stderr.Len() > 0 {
		if output != "" {
			output += "\n"
		}
		output += stderr.String()
	}
	return output, err
}
