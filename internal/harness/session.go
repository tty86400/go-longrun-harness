package harness

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"longrunharness/internal/config"
)

type Session struct {
	dir          string
	artifactsDir string
}

func NewSession(cfg *config.Config) (*Session, error) {
	timestamp := time.Now().Format("20060102-150405")
	safeName := sanitizeName(cfg.Session.Name)
	dir := filepath.Join(cfg.Session.OutputDir, safeName+"-"+timestamp)
	artifactsDir := filepath.Join(dir, "artifacts")

	if err := os.MkdirAll(artifactsDir, 0o755); err != nil {
		return nil, err
	}

	return &Session{
		dir:          dir,
		artifactsDir: artifactsDir,
	}, nil
}

func (s *Session) Dir() string { return s.dir }

func (s *Session) SaveState(state *State) error {
	payload, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.dir, "state.json"), payload, 0o644)
}

func (s *Session) AppendEvent(event Event) error {
	fh, err := os.OpenFile(filepath.Join(s.dir, "transcript.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer fh.Close()

	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = fh.Write(append(payload, '\n'))
	return err
}

func (s *Session) WriteArtifact(name string, content string) (string, error) {
	safe := sanitizeName(name)
	if !strings.HasSuffix(safe, ".txt") && !strings.HasSuffix(safe, ".json") && !strings.HasSuffix(safe, ".md") {
		safe += ".txt"
	}
	path := filepath.Join(s.artifactsDir, safe)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func (s *Session) WriteRunReport(markdown string) (string, error) {
	path := filepath.Join(s.dir, "RUN_REPORT.md")
	return path, os.WriteFile(path, []byte(markdown), 0o644)
}

var nonSafeName = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func sanitizeName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "artifact"
	}
	s = strings.ReplaceAll(s, " ", "-")
	s = nonSafeName.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "artifact"
	}
	return s
}

var _ = fmt.Sprintf
