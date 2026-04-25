package tools

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"longrunharness/internal/config"
)

type FilesReadTool struct{ cfg config.FilesToolConfig }
type FilesWriteTool struct{ cfg config.FilesToolConfig }
type FilesAppendTool struct{ cfg config.FilesToolConfig }
type FilesListTool struct{ cfg config.FilesToolConfig }

func NewFilesReadTool(cfg config.FilesToolConfig) *FilesReadTool   { return &FilesReadTool{cfg: cfg} }
func NewFilesWriteTool(cfg config.FilesToolConfig) *FilesWriteTool { return &FilesWriteTool{cfg: cfg} }
func NewFilesAppendTool(cfg config.FilesToolConfig) *FilesAppendTool {
	return &FilesAppendTool{cfg: cfg}
}
func NewFilesListTool(cfg config.FilesToolConfig) *FilesListTool { return &FilesListTool{cfg: cfg} }

func (t *FilesReadTool) Name() string   { return "files.read" }
func (t *FilesWriteTool) Name() string  { return "files.write" }
func (t *FilesAppendTool) Name() string { return "files.append" }
func (t *FilesListTool) Name() string   { return "files.list" }

func (t *FilesReadTool) Description() string {
	return "Read a text file from the workspace. Large files are truncated."
}
func (t *FilesWriteTool) Description() string {
	return "Write a text file inside the workspace, creating parent directories if needed."
}
func (t *FilesAppendTool) Description() string {
	return "Append text to a file inside the workspace."
}
func (t *FilesListTool) Description() string {
	return "List files inside the workspace, optionally recursively."
}

func (t *FilesReadTool) JSONSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{"type": "string"},
		},
		"required": []string{"path"},
	}
}
func (t *FilesWriteTool) JSONSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path":      map[string]any{"type": "string"},
			"content":   map[string]any{"type": "string"},
			"overwrite": map[string]any{"type": "boolean"},
		},
		"required": []string{"path", "content"},
	}
}
func (t *FilesAppendTool) JSONSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path":    map[string]any{"type": "string"},
			"content": map[string]any{"type": "string"},
		},
		"required": []string{"path", "content"},
	}
}
func (t *FilesListTool) JSONSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path":        map[string]any{"type": "string"},
			"recursive":   map[string]any{"type": "boolean"},
			"max_entries": map[string]any{"type": "integer"},
		},
	}
}

func (t *FilesReadTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	_ = ctx
	path := getStringArg(args, "path")
	abs, err := safeJoin(t.cfg.RootDir, path)
	if err != nil {
		return Result{}, err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return Result{OK: false, Output: err.Error()}, nil
	}
	out := string(data)
	truncated := false
	if t.cfg.MaxReadBytes > 0 && len(out) > t.cfg.MaxReadBytes {
		out = out[:t.cfg.MaxReadBytes] + "\n\n[truncated]"
		truncated = true
	}
	return Result{
		OK:        true,
		Output:    out,
		Truncated: truncated,
		Metadata: map[string]any{
			"path": abs,
		},
	}, nil
}

func (t *FilesWriteTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	_ = ctx
	path := getStringArg(args, "path")
	content := getStringArg(args, "content")
	overwrite := getBoolArg(args, "overwrite", true)

	abs, err := safeJoin(t.cfg.RootDir, path)
	if err != nil {
		return Result{}, err
	}
	if !overwrite {
		if _, err := os.Stat(abs); err == nil {
			return Result{OK: false, Output: "target file already exists and overwrite=false"}, nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return Result{}, err
	}
	if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
		return Result{}, err
	}
	return Result{
		OK:     true,
		Output: fmt.Sprintf("wrote %d bytes to %s", len(content), abs),
		Metadata: map[string]any{
			"path": abs,
			"size": len(content),
		},
	}, nil
}

func (t *FilesAppendTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	_ = ctx
	path := getStringArg(args, "path")
	content := getStringArg(args, "content")

	abs, err := safeJoin(t.cfg.RootDir, path)
	if err != nil {
		return Result{}, err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return Result{}, err
	}
	fh, err := os.OpenFile(abs, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return Result{}, err
	}
	defer fh.Close()

	if _, err := fh.WriteString(content); err != nil {
		return Result{}, err
	}
	return Result{
		OK:     true,
		Output: fmt.Sprintf("appended %d bytes to %s", len(content), abs),
		Metadata: map[string]any{
			"path": abs,
			"size": len(content),
		},
	}, nil
}

func (t *FilesListTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	_ = ctx
	path := getStringArg(args, "path")
	if path == "" {
		path = "."
	}
	recursive := getBoolArg(args, "recursive", false)
	maxEntries := getIntArg(args, "max_entries", t.cfg.MaxListEntries)

	abs, err := safeJoin(t.cfg.RootDir, path)
	if err != nil {
		return Result{}, err
	}

	var entries []string
	if recursive {
		err = filepath.WalkDir(abs, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if len(entries) >= maxEntries {
				return fs.SkipAll
			}
			rel, err := filepath.Rel(t.cfg.RootDir, p)
			if err != nil {
				return err
			}
			label := rel
			if d.IsDir() {
				label += "/"
			}
			entries = append(entries, label)
			return nil
		})
		if err != nil {
			return Result{OK: false, Output: err.Error()}, nil
		}
	} else {
		dirEntries, err := os.ReadDir(abs)
		if err != nil {
			return Result{OK: false, Output: err.Error()}, nil
		}
		for _, entry := range dirEntries {
			if len(entries) >= maxEntries {
				break
			}
			name := entry.Name()
			if entry.IsDir() {
				name += "/"
			}
			entries = append(entries, name)
		}
		sort.Strings(entries)
	}

	return Result{
		OK:     true,
		Output: strings.Join(entries, "\n"),
		Metadata: map[string]any{
			"path":        abs,
			"recursive":   recursive,
			"max_entries": maxEntries,
		},
	}, nil
}

func safeJoin(root, rel string) (string, error) {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	joined := filepath.Join(rootAbs, rel)
	targetAbs, err := filepath.Abs(joined)
	if err != nil {
		return "", err
	}
	if targetAbs != rootAbs && !strings.HasPrefix(targetAbs, rootAbs+string(os.PathSeparator)) {
		return "", fmt.Errorf("path escapes root: %s", rel)
	}
	return targetAbs, nil
}
