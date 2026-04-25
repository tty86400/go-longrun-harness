package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	Objective string          `json:"objective" yaml:"objective"`
	Session   SessionConfig   `json:"session" yaml:"session"`
	Workspace string          `json:"workspace" yaml:"workspace"`
	Actor     ProviderConfig  `json:"actor" yaml:"actor"`
	Reviewer  *ProviderConfig `json:"reviewer,omitempty" yaml:"reviewer,omitempty"`
	Limits    LimitsConfig    `json:"limits" yaml:"limits"`
	Memory    MemoryConfig    `json:"memory" yaml:"memory"`
	Review    ReviewConfig    `json:"review" yaml:"review"`
	Tools     ToolsConfig     `json:"tools" yaml:"tools"`
	Prompt    PromptConfig    `json:"prompt" yaml:"prompt"`
}

type SessionConfig struct {
	Name      string `json:"name" yaml:"name"`
	OutputDir string `json:"output_dir" yaml:"output_dir"`
}

type ProviderConfig struct {
	Kind            string            `json:"kind" yaml:"kind"`
	Name            string            `json:"name" yaml:"name"`
	Model           string            `json:"model" yaml:"model"`
	BaseURL         string            `json:"base_url" yaml:"base_url"`
	ChatPath        string            `json:"chat_path" yaml:"chat_path"`
	Endpoint        string            `json:"endpoint" yaml:"endpoint"`
	Method          string            `json:"method" yaml:"method"`
	APIKeyEnv       string            `json:"api_key_env" yaml:"api_key_env"`
	AuthHeader      string            `json:"auth_header" yaml:"auth_header"`
	AuthPrefix      string            `json:"auth_prefix" yaml:"auth_prefix"`
	Headers         map[string]string `json:"headers" yaml:"headers"`
	Timeout         string            `json:"timeout" yaml:"timeout"`
	Temperature     float64           `json:"temperature" yaml:"temperature"`
	MaxOutputTokens int               `json:"max_output_tokens" yaml:"max_output_tokens"`
	JSONMode        bool              `json:"json_mode" yaml:"json_mode"`

	Body             map[string]any `json:"body" yaml:"body"`
	MessageFieldPath string         `json:"message_field_path" yaml:"message_field_path"`
	ResponseTextPath string         `json:"response_text_path" yaml:"response_text_path"`
	ResponseIDPath   string         `json:"response_id_path" yaml:"response_id_path"`
	ScriptFile       string         `json:"script_file" yaml:"script_file"`
}

type LimitsConfig struct {
	MaxSteps               int    `json:"max_steps" yaml:"max_steps"`
	MaxWallClock           string `json:"max_wall_clock" yaml:"max_wall_clock"`
	MaxActionsPerStep      int    `json:"max_actions_per_step" yaml:"max_actions_per_step"`
	MaxConsecutiveFailures int    `json:"max_consecutive_failures" yaml:"max_consecutive_failures"`
}

type MemoryConfig struct {
	KeepRecentEvents int `json:"keep_recent_events" yaml:"keep_recent_events"`
	SummarizeEvery   int `json:"summarize_every" yaml:"summarize_every"`
	MaxPromptChars   int `json:"max_prompt_chars" yaml:"max_prompt_chars"`
}

type ReviewConfig struct {
	EveryNSteps int `json:"every_n_steps" yaml:"every_n_steps"`
}

type PromptConfig struct {
	Language string `json:"language" yaml:"language"`
}

type ToolsConfig struct {
	Shell     ShellToolConfig     `json:"shell" yaml:"shell"`
	Files     FilesToolConfig     `json:"files" yaml:"files"`
	Git       GitToolConfig       `json:"git" yaml:"git"`
	Benchmark BenchmarkToolConfig `json:"benchmark" yaml:"benchmark"`
}

type ShellToolConfig struct {
	Enabled        bool   `json:"enabled" yaml:"enabled"`
	WorkingDir     string `json:"working_dir" yaml:"working_dir"`
	Timeout        string `json:"timeout" yaml:"timeout"`
	AllowUnsafe    bool   `json:"allow_unsafe" yaml:"allow_unsafe"`
	MaxOutputBytes int    `json:"max_output_bytes" yaml:"max_output_bytes"`
}

type FilesToolConfig struct {
	Enabled        bool   `json:"enabled" yaml:"enabled"`
	RootDir        string `json:"root_dir" yaml:"root_dir"`
	MaxReadBytes   int    `json:"max_read_bytes" yaml:"max_read_bytes"`
	MaxListEntries int    `json:"max_list_entries" yaml:"max_list_entries"`
}

type GitToolConfig struct {
	Enabled    bool   `json:"enabled" yaml:"enabled"`
	WorkingDir string `json:"working_dir" yaml:"working_dir"`
}

type BenchmarkToolConfig struct {
	Enabled        bool   `json:"enabled" yaml:"enabled"`
	WorkingDir     string `json:"working_dir" yaml:"working_dir"`
	DefaultCommand string `json:"default_command" yaml:"default_command"`
	Timeout        string `json:"timeout" yaml:"timeout"`
	MaxOutputBytes int    `json:"max_output_bytes" yaml:"max_output_bytes"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	cfg.applyDefaults()
	if err := cfg.resolvePaths(filepath.Dir(path)); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if strings.TrimSpace(c.Session.OutputDir) == "" {
		c.Session.OutputDir = "./runs"
	}
	if c.Limits.MaxSteps <= 0 {
		c.Limits.MaxSteps = 20
	}
	if strings.TrimSpace(c.Limits.MaxWallClock) == "" {
		c.Limits.MaxWallClock = "30m"
	}
	if c.Limits.MaxActionsPerStep <= 0 {
		c.Limits.MaxActionsPerStep = 3
	}
	if c.Limits.MaxConsecutiveFailures <= 0 {
		c.Limits.MaxConsecutiveFailures = 4
	}
	if c.Memory.KeepRecentEvents <= 0 {
		c.Memory.KeepRecentEvents = 12
	}
	if c.Memory.SummarizeEvery <= 0 {
		c.Memory.SummarizeEvery = 6
	}
	if c.Memory.MaxPromptChars <= 0 {
		c.Memory.MaxPromptChars = 40000
	}
	if c.Review.EveryNSteps < 0 {
		c.Review.EveryNSteps = 0
	}
	if strings.TrimSpace(c.Prompt.Language) == "" {
		c.Prompt.Language = "zh-CN"
	}
	if c.Actor.MaxOutputTokens <= 0 {
		c.Actor.MaxOutputTokens = 1800
	}
	if c.Actor.Temperature == 0 {
		c.Actor.Temperature = 0.2
	}
	if strings.TrimSpace(c.Actor.Timeout) == "" {
		c.Actor.Timeout = "90s"
	}
	if c.Reviewer != nil {
		if c.Reviewer.MaxOutputTokens <= 0 {
			c.Reviewer.MaxOutputTokens = 1200
		}
		if c.Reviewer.Temperature == 0 {
			c.Reviewer.Temperature = 0.1
		}
		if strings.TrimSpace(c.Reviewer.Timeout) == "" {
			c.Reviewer.Timeout = "90s"
		}
	}
	if c.Tools.Shell.MaxOutputBytes <= 0 {
		c.Tools.Shell.MaxOutputBytes = 64 * 1024
	}
	if strings.TrimSpace(c.Tools.Shell.Timeout) == "" {
		c.Tools.Shell.Timeout = "2m"
	}
	if c.Tools.Files.MaxReadBytes <= 0 {
		c.Tools.Files.MaxReadBytes = 32 * 1024
	}
	if c.Tools.Files.MaxListEntries <= 0 {
		c.Tools.Files.MaxListEntries = 200
	}
	if strings.TrimSpace(c.Tools.Benchmark.Timeout) == "" {
		c.Tools.Benchmark.Timeout = "5m"
	}
	if c.Tools.Benchmark.MaxOutputBytes <= 0 {
		c.Tools.Benchmark.MaxOutputBytes = 64 * 1024
	}
}

func (c *Config) resolvePaths(baseDir string) error {
	var err error
	if strings.TrimSpace(c.Workspace) == "" {
		c.Workspace = "."
	}
	c.Workspace, err = resolveMaybeRelative(baseDir, c.Workspace)
	if err != nil {
		return err
	}

	c.Session.OutputDir, err = resolveMaybeRelative(baseDir, c.Session.OutputDir)
	if err != nil {
		return err
	}

	if c.Tools.Shell.Enabled {
		if strings.TrimSpace(c.Tools.Shell.WorkingDir) == "" {
			c.Tools.Shell.WorkingDir = c.Workspace
		}
		c.Tools.Shell.WorkingDir, err = resolveMaybeRelative(baseDir, c.Tools.Shell.WorkingDir)
		if err != nil {
			return err
		}
	}

	if c.Tools.Files.Enabled {
		if strings.TrimSpace(c.Tools.Files.RootDir) == "" {
			c.Tools.Files.RootDir = c.Workspace
		}
		c.Tools.Files.RootDir, err = resolveMaybeRelative(baseDir, c.Tools.Files.RootDir)
		if err != nil {
			return err
		}
	}

	if c.Tools.Git.Enabled {
		if strings.TrimSpace(c.Tools.Git.WorkingDir) == "" {
			c.Tools.Git.WorkingDir = c.Workspace
		}
		c.Tools.Git.WorkingDir, err = resolveMaybeRelative(baseDir, c.Tools.Git.WorkingDir)
		if err != nil {
			return err
		}
	}

	if c.Tools.Benchmark.Enabled {
		if strings.TrimSpace(c.Tools.Benchmark.WorkingDir) == "" {
			c.Tools.Benchmark.WorkingDir = c.Workspace
		}
		c.Tools.Benchmark.WorkingDir, err = resolveMaybeRelative(baseDir, c.Tools.Benchmark.WorkingDir)
		if err != nil {
			return err
		}
	}

	if strings.EqualFold(c.Actor.Kind, "mock") && strings.TrimSpace(c.Actor.ScriptFile) != "" {
		c.Actor.ScriptFile, err = resolveMaybeRelative(baseDir, c.Actor.ScriptFile)
		if err != nil {
			return err
		}
	}
	if c.Reviewer != nil && strings.EqualFold(c.Reviewer.Kind, "mock") && strings.TrimSpace(c.Reviewer.ScriptFile) != "" {
		c.Reviewer.ScriptFile, err = resolveMaybeRelative(baseDir, c.Reviewer.ScriptFile)
		if err != nil {
			return err
		}
	}

	return nil
}

func resolveMaybeRelative(baseDir, value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		return value, nil
	}
	if filepath.IsAbs(value) {
		return filepath.Clean(value), nil
	}
	return filepath.Abs(filepath.Join(baseDir, value))
}

func (c *Config) Validate() error {
	if strings.TrimSpace(c.Session.Name) == "" {
		c.Session.Name = "longrun-harness"
	}
	if strings.TrimSpace(c.Workspace) == "" {
		return fmt.Errorf("workspace must not be empty")
	}
	if strings.TrimSpace(c.Actor.Kind) == "" {
		return fmt.Errorf("actor.kind must not be empty")
	}
	if _, err := time.ParseDuration(c.Limits.MaxWallClock); err != nil {
		return fmt.Errorf("limits.max_wall_clock: %w", err)
	}
	if c.Tools.Shell.Enabled {
		if _, err := time.ParseDuration(c.Tools.Shell.Timeout); err != nil {
			return fmt.Errorf("tools.shell.timeout: %w", err)
		}
	}
	if c.Tools.Benchmark.Enabled {
		if _, err := time.ParseDuration(c.Tools.Benchmark.Timeout); err != nil {
			return fmt.Errorf("tools.benchmark.timeout: %w", err)
		}
	}
	if _, err := time.ParseDuration(c.Actor.Timeout); err != nil {
		return fmt.Errorf("actor.timeout: %w", err)
	}
	if c.Reviewer != nil {
		if _, err := time.ParseDuration(c.Reviewer.Timeout); err != nil {
			return fmt.Errorf("reviewer.timeout: %w", err)
		}
	}
	return nil
}

func (l LimitsConfig) MaxWallClockDuration() time.Duration {
	d, err := time.ParseDuration(l.MaxWallClock)
	if err != nil {
		return 30 * time.Minute
	}
	return d
}

func (p ProviderConfig) TimeoutDuration() time.Duration {
	d, err := time.ParseDuration(p.Timeout)
	if err != nil {
		return 90 * time.Second
	}
	return d
}

func (s ShellToolConfig) TimeoutDuration() time.Duration {
	d, err := time.ParseDuration(s.Timeout)
	if err != nil {
		return 2 * time.Minute
	}
	return d
}

func (b BenchmarkToolConfig) TimeoutDuration() time.Duration {
	d, err := time.ParseDuration(b.Timeout)
	if err != nil {
		return 5 * time.Minute
	}
	return d
}
