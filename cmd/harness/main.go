package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"longrunharness/internal/config"
	"longrunharness/internal/harness"
	"longrunharness/internal/provider"
	"longrunharness/internal/tools"
)

func main() {
	var (
		configPath = flag.String("config", "", "Path to JSON config file")
		taskPath   = flag.String("task", "", "Path to a task/objective markdown or text file")
		objective  = flag.String("objective", "", "Objective text (overrides config.objective)")
	)
	flag.Parse()

	if strings.TrimSpace(*configPath) == "" {
		fmt.Fprintln(os.Stderr, "missing required -config")
		os.Exit(2)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	finalObjective, err := resolveObjective(cfg, *taskPath, *objective)
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve objective: %v\n", err)
		os.Exit(1)
	}

	actor, err := provider.New(cfg.Actor)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create actor provider: %v\n", err)
		os.Exit(1)
	}

	var reviewer provider.Provider
	if cfg.Reviewer != nil {
		reviewer, err = provider.New(*cfg.Reviewer)
		if err != nil {
			fmt.Fprintf(os.Stderr, "create reviewer provider: %v\n", err)
			os.Exit(1)
		}
	}

	registry, err := tools.NewRegistry(cfg.Tools)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create tool registry: %v\n", err)
		os.Exit(1)
	}

	session, err := harness.NewSession(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create session: %v\n", err)
		os.Exit(1)
	}

	engine := harness.NewEngine(cfg, actor, reviewer, registry, session)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Limits.MaxWallClockDuration()+30*time.Second)
	defer cancel()

	result, err := engine.Run(ctx, finalObjective)
	if err != nil {
		fmt.Fprintf(os.Stderr, "run harness: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Session directory: %s\n", session.Dir())
	fmt.Printf("Report: %s\n", filepath.Join(session.Dir(), "RUN_REPORT.md"))
	fmt.Printf("Completed: %v\n", result.State.Completed)
	fmt.Printf("Steps: %d\n", result.State.Step)
	if strings.TrimSpace(result.State.FinalAnswer) != "" {
		fmt.Println("\nFinal answer:")
		fmt.Println(result.State.FinalAnswer)
	}
}

func resolveObjective(cfg *config.Config, taskPath string, cliObjective string) (string, error) {
	if strings.TrimSpace(cliObjective) != "" {
		return strings.TrimSpace(cliObjective), nil
	}
	if strings.TrimSpace(taskPath) != "" {
		data, err := os.ReadFile(taskPath)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(data)), nil
	}
	if strings.TrimSpace(cfg.Objective) != "" {
		return strings.TrimSpace(cfg.Objective), nil
	}
	return "", fmt.Errorf("no objective provided; use -task, -objective, or config.objective")
}
