package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"longrunharness/internal/config"
	"longrunharness/internal/provider"
	"longrunharness/internal/tools"
)

type Engine struct {
	cfg      *config.Config
	actor    provider.Provider
	reviewer provider.Provider
	tools    *tools.Registry
	session  *Session
}

func NewEngine(cfg *config.Config, actor provider.Provider, reviewer provider.Provider, registry *tools.Registry, session *Session) *Engine {
	return &Engine{
		cfg:      cfg,
		actor:    actor,
		reviewer: reviewer,
		tools:    registry,
		session:  session,
	}
}

func (e *Engine) Run(ctx context.Context, objective string) (*RunResult, error) {
	now := time.Now()
	state := &State{
		Objective:      strings.TrimSpace(objective),
		StartedAt:      now,
		UpdatedAt:      now,
		Plan:           []string{"Inspect the current workspace and gather evidence before making changes."},
		Todo:           []string{"Reach the objective with incremental, testable steps."},
		RecentEvents:   []Event{},
		RollingSummary: "",
	}
	if err := e.addEvent(state, Event{
		Timestamp: now,
		Step:      0,
		Kind:      "objective",
		Content:   state.Objective,
	}); err != nil {
		return nil, err
	}

	if err := e.session.SaveState(state); err != nil {
		return nil, err
	}

	deadline := state.StartedAt.Add(e.cfg.Limits.MaxWallClockDuration())

	for step := 1; step <= e.cfg.Limits.MaxSteps; step++ {
		if time.Now().After(deadline) {
			break
		}

		state.Step = step
		state.UpdatedAt = time.Now()

		decision, rawDecision, err := e.askActor(ctx, state)
		if err != nil {
			state.ConsecutiveFailures++
			_ = e.addEvent(state, Event{
				Timestamp: time.Now(),
				Step:      state.Step,
				Kind:      "actor_error",
				Content:   err.Error(),
			})
			_ = e.session.SaveState(state)
			if state.ConsecutiveFailures >= e.cfg.Limits.MaxConsecutiveFailures {
				break
			}
			continue
		}

		state.Plan = mergeUnique(decision.UpdatedPlan)
		if strings.TrimSpace(decision.SituationAssessment) != "" {
			state.RollingSummary = mergeText(state.RollingSummary, decision.SituationAssessment)
		}
		_ = e.addEvent(state, Event{
			Timestamp: time.Now(),
			Step:      state.Step,
			Kind:      "actor_decision",
			Content:   rawDecision,
		})

		if decision.Done {
			state.Completed = true
			state.FinalAnswer = strings.TrimSpace(decision.FinalAnswer)
			state.UpdatedAt = time.Now()
			break
		}

		actions := decision.Actions
		if len(actions) > e.cfg.Limits.MaxActionsPerStep {
			actions = actions[:e.cfg.Limits.MaxActionsPerStep]
		}

		stepFailed := false
		if len(actions) == 0 {
			stepFailed = true
			_ = e.addEvent(state, Event{
				Timestamp: time.Now(),
				Step:      state.Step,
				Kind:      "noop",
				Content:   "actor returned no actions and did not mark the task as done",
			})
		}

		for i, action := range actions {
			result, artifactPath, execErr := e.executeTool(ctx, state, i+1, action)
			if execErr != nil {
				stepFailed = true
				_ = e.addEvent(state, Event{
					Timestamp: time.Now(),
					Step:      state.Step,
					Kind:      "tool_error",
					Tool:      action.Tool,
					Content:   execErr.Error(),
				})
				continue
			}
			if !result.OK {
				stepFailed = true
			}
			_ = e.addEvent(state, Event{
				Timestamp: time.Now(),
				Step:      state.Step,
				Kind:      "tool_result",
				Tool:      action.Tool,
				OK:        result.OK,
				Artifact:  artifactPath,
				Title:     action.Reason,
				Content:   renderToolObservation(action, result),
			})
		}

		if e.reviewer != nil && e.cfg.Review.EveryNSteps > 0 && step%e.cfg.Review.EveryNSteps == 0 {
			report, rawReview, reviewErr := e.askReviewer(ctx, state)
			if reviewErr == nil {
				_ = e.addEvent(state, Event{
					Timestamp: time.Now(),
					Step:      state.Step,
					Kind:      "review",
					Content:   rawReview,
				})
				if len(report.RevisedPlan) > 0 {
					state.Plan = mergeUnique(report.RevisedPlan)
				}
				if len(report.UpdatedTodo) > 0 {
					state.Todo = mergeUnique(report.UpdatedTodo)
				}
				if strings.TrimSpace(report.ProgressAssessment) != "" {
					state.RollingSummary = mergeText(state.RollingSummary, report.ProgressAssessment)
				}
				if strings.TrimSpace(report.NextPriority) != "" {
					state.Todo = mergeUnique(append([]string{report.NextPriority}, state.Todo...))
				}
				if report.ShouldSummarize {
					_ = e.summarize(ctx, state)
				}
			} else {
				_ = e.addEvent(state, Event{
					Timestamp: time.Now(),
					Step:      state.Step,
					Kind:      "review_error",
					Content:   reviewErr.Error(),
				})
			}
		}

		if e.shouldSummarize(state) {
			_ = e.summarize(ctx, state)
		}

		if stepFailed {
			state.ConsecutiveFailures++
		} else {
			state.ConsecutiveFailures = 0
		}

		if err := e.session.SaveState(state); err != nil {
			return nil, err
		}

		if state.ConsecutiveFailures >= e.cfg.Limits.MaxConsecutiveFailures {
			break
		}
	}

	if !state.Completed && strings.TrimSpace(state.FinalAnswer) == "" {
		state.FinalAnswer = "Harness stopped before the task was explicitly marked as complete. Check RUN_REPORT.md, state.json, and transcript.jsonl for details."
	}
	state.UpdatedAt = time.Now()

	if err := e.session.SaveState(state); err != nil {
		return nil, err
	}

	report := e.buildRunReport(state)
	if _, err := e.session.WriteRunReport(report); err != nil {
		return nil, err
	}

	return &RunResult{State: state}, nil
}

func (e *Engine) askActor(ctx context.Context, state *State) (ActorDecision, string, error) {
	messages := []provider.Message{
		{Role: "system", Content: buildActorSystemPrompt(e.tools.CatalogJSON(), e.cfg.Limits.MaxActionsPerStep, e.cfg.Prompt.Language)},
		{Role: "user", Content: buildActorUserPrompt(state, e.cfg.Limits.MaxSteps)},
	}
	return callJSON[ActorDecision](ctx, e.actor, e.cfg.Actor, messages)
}

func (e *Engine) askReviewer(ctx context.Context, state *State) (ReviewReport, string, error) {
	providerCfg := e.cfg.Actor
	if e.cfg.Reviewer != nil {
		providerCfg = *e.cfg.Reviewer
	}
	messages := []provider.Message{
		{Role: "system", Content: buildReviewerSystemPrompt(e.cfg.Prompt.Language)},
		{Role: "user", Content: buildReviewerUserPrompt(state)},
	}
	currentProvider := e.actor
	if e.reviewer != nil {
		currentProvider = e.reviewer
	}
	return callJSON[ReviewReport](ctx, currentProvider, providerCfg, messages)
}

func (e *Engine) summarize(ctx context.Context, state *State) error {
	providerCfg := e.cfg.Actor
	currentProvider := e.actor
	if e.reviewer != nil && e.cfg.Reviewer != nil {
		providerCfg = *e.cfg.Reviewer
		currentProvider = e.reviewer
	}

	report, raw, err := callJSON[SummaryReport](ctx, currentProvider, providerCfg, []provider.Message{
		{Role: "system", Content: buildSummarizerSystemPrompt(e.cfg.Prompt.Language)},
		{Role: "user", Content: buildSummarizerUserPrompt(state)},
	})
	if err != nil {
		return err
	}

	if strings.TrimSpace(report.RollingSummary) != "" {
		state.RollingSummary = strings.TrimSpace(report.RollingSummary)
	}
	if len(report.CarryOverPlan) > 0 {
		state.Plan = mergeUnique(report.CarryOverPlan)
	}
	if len(report.CarryOverTodo) > 0 {
		state.Todo = mergeUnique(report.CarryOverTodo)
	}

	if len(state.RecentEvents) > e.cfg.Memory.KeepRecentEvents {
		state.RecentEvents = append([]Event(nil), state.RecentEvents[len(state.RecentEvents)-e.cfg.Memory.KeepRecentEvents:]...)
	}

	return e.addEvent(state, Event{
		Timestamp: time.Now(),
		Step:      state.Step,
		Kind:      "summary",
		Content:   raw,
	})
}

func (e *Engine) executeTool(ctx context.Context, state *State, actionIndex int, action ToolCall) (tools.Result, string, error) {
	result, err := e.tools.Execute(ctx, action.Tool, action.Args)
	if err != nil {
		return tools.Result{}, "", err
	}
	artifactName := fmt.Sprintf("step-%03d-action-%02d-%s.txt", state.Step, actionIndex, strings.ReplaceAll(action.Tool, ".", "_"))
	artifactBody := renderToolObservation(action, result)
	artifactPath, artifactErr := e.session.WriteArtifact(artifactName, artifactBody)
	if artifactErr != nil {
		return result, "", artifactErr
	}
	rel, _ := filepath.Rel(e.session.Dir(), artifactPath)
	return result, rel, nil
}

func renderToolObservation(action ToolCall, result tools.Result) string {
	payload, _ := json.MarshalIndent(action.Args, "", "  ")
	var b strings.Builder
	fmt.Fprintf(&b, "tool: %s\n", action.Tool)
	fmt.Fprintf(&b, "reason: %s\n", strings.TrimSpace(action.Reason))
	fmt.Fprintf(&b, "ok: %v\n", result.OK)
	fmt.Fprintf(&b, "exit_code: %d\n", result.ExitCode)
	fmt.Fprintf(&b, "args: %s\n", string(payload))
	if len(result.Metadata) > 0 {
		meta, _ := json.MarshalIndent(result.Metadata, "", "  ")
		fmt.Fprintf(&b, "metadata: %s\n", string(meta))
	}
	b.WriteString("output:\n")
	b.WriteString(strings.TrimSpace(result.Output))
	return strings.TrimSpace(b.String())
}

func (e *Engine) shouldSummarize(state *State) bool {
	if e.cfg.Memory.SummarizeEvery > 0 && state.Step > 0 && state.Step%e.cfg.Memory.SummarizeEvery == 0 {
		return true
	}
	estimate := len(buildActorUserPrompt(state, e.cfg.Limits.MaxSteps)) + len(buildActorSystemPrompt(e.tools.CatalogJSON(), e.cfg.Limits.MaxActionsPerStep, e.cfg.Prompt.Language))
	return estimate > e.cfg.Memory.MaxPromptChars
}

func (e *Engine) addEvent(state *State, event Event) error {
	state.RecentEvents = append(state.RecentEvents, event)
	if len(state.RecentEvents) > e.cfg.Memory.KeepRecentEvents*2 {
		state.RecentEvents = append([]Event(nil), state.RecentEvents[len(state.RecentEvents)-e.cfg.Memory.KeepRecentEvents*2:]...)
	}
	return e.session.AppendEvent(event)
}

func mergeUnique(items []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func mergeText(parts ...string) string {
	seen := map[string]struct{}{}
	out := []string{}
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return strings.Join(out, "\n\n")
}

func (e *Engine) buildRunReport(state *State) string {
	return fmt.Sprintf(`# Run Report

## Objective
%s

## Status
- Completed: %v
- Steps executed: %d
- Started at: %s
- Updated at: %s
- Consecutive failures at stop: %d

## Final answer
%s

## Rolling summary
%s

## Plan
%s

## Todo
%s

## Session artifacts
- state.json
- transcript.jsonl
- artifacts/
`, state.Objective, state.Completed, state.Step, state.StartedAt.Format(time.RFC3339), state.UpdatedAt.Format(time.RFC3339), state.ConsecutiveFailures, blankToPlaceholder(state.FinalAnswer), blankToPlaceholder(state.RollingSummary), numberedList(state.Plan), numberedList(state.Todo))
}
