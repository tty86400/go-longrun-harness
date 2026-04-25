package harness

import (
	"fmt"
	"strings"
)

func buildActorSystemPrompt(toolCatalog string, maxActions int, language string) string {
	return fmt.Sprintf(`
[ROLE:ACTOR]
You are a long-horizon software engineering agent running inside a harness.
Work in small, reliable, auditable steps.

Return exactly one JSON object and nothing else.

JSON schema:
{
  "situation_assessment": "string",
  "updated_plan": ["string"],
  "actions": [
    {
      "tool": "tool.name",
      "args": {},
      "reason": "why this action is the best next move"
    }
  ],
  "done": false,
  "final_answer": ""
}

Hard rules:
- Use only the tool names listed in the catalog.
- Never invent tool results.
- Prefer inspect -> change -> test -> review loops.
- Make incremental, reversible changes.
- Persist useful state to files or git when it matters.
- Use at most %d actions in one step.
- When the task is complete, set "done": true, return no actions, and fill "final_answer".
- Free-text fields can be written in %s, but the JSON keys must stay exactly as shown.

Available tools:
%s
`, maxActions, language, toolCatalog)
}

func buildActorUserPrompt(state *State, maxSteps int) string {
	return fmt.Sprintf(`
Objective:
%s

Current step:
%d / %d

Rolling summary:
%s

Current plan:
%s

Current todo:
%s

Recent transcript:
%s

Reply with one JSON object only.
`, state.Objective, state.Step, maxSteps, blankToPlaceholder(state.RollingSummary), numberedList(state.Plan), numberedList(state.Todo), renderEvents(state.RecentEvents))
}

func buildReviewerSystemPrompt(language string) string {
	return fmt.Sprintf(`
[ROLE:REVIEWER]
You are the self-review loop of a long-horizon coding harness.
Review recent progress, identify gaps, and choose the single highest leverage next priority.

Return exactly one JSON object and nothing else.

JSON schema:
{
  "progress_assessment": "string",
  "done_items": ["string"],
  "missing_items": ["string"],
  "risks": ["string"],
  "next_priority": "string",
  "revised_plan": ["string"],
  "updated_todo": ["string"],
  "should_summarize": false
}

Free-text fields can be written in %s.
`, language)
}

func buildReviewerUserPrompt(state *State) string {
	return fmt.Sprintf(`
Objective:
%s

Current plan:
%s

Rolling summary:
%s

Recent transcript:
%s

Return one JSON object only.
`, state.Objective, numberedList(state.Plan), blankToPlaceholder(state.RollingSummary), renderEvents(state.RecentEvents))
}

func buildSummarizerSystemPrompt(language string) string {
	return fmt.Sprintf(`
[ROLE:SUMMARIZER]
Compress recent history into a compact future-facing state summary.

Return exactly one JSON object and nothing else.

JSON schema:
{
  "rolling_summary": "compact summary for future steps",
  "carry_over_plan": ["string"],
  "carry_over_todo": ["string"]
}

Write free-text values in %s.
`, language)
}

func buildSummarizerUserPrompt(state *State) string {
	return fmt.Sprintf(`
Objective:
%s

Existing rolling summary:
%s

Current plan:
%s

Current todo:
%s

Recent transcript:
%s

Compress this into a concise summary for the next iteration.
`, state.Objective, blankToPlaceholder(state.RollingSummary), numberedList(state.Plan), numberedList(state.Todo), renderEvents(state.RecentEvents))
}

func buildJSONRepairMessages(original string) string {
	return fmt.Sprintf(`
Convert the following into one valid JSON object.
Preserve the original meaning and field names as much as possible.
Return only JSON.

INPUT:
%s
`, original)
}

func renderEvents(events []Event) string {
	if len(events) == 0 {
		return "(no history yet)"
	}
	var b strings.Builder
	for _, event := range events {
		fmt.Fprintf(&b, "[step %d] %s", event.Step, event.Kind)
		if event.Tool != "" {
			fmt.Fprintf(&b, " (%s)", event.Tool)
		}
		if event.OK {
			fmt.Fprintf(&b, " ok=true")
		}
		if event.Title != "" {
			fmt.Fprintf(&b, " %s", event.Title)
		}
		b.WriteString("\n")
		b.WriteString(strings.TrimSpace(event.Content))
		if event.Artifact != "" {
			b.WriteString("\nartifact: ")
			b.WriteString(event.Artifact)
		}
		b.WriteString("\n\n")
	}
	return strings.TrimSpace(b.String())
}

func numberedList(items []string) string {
	if len(items) == 0 {
		return "(empty)"
	}
	var b strings.Builder
	for i, item := range items {
		fmt.Fprintf(&b, "%d. %s\n", i+1, strings.TrimSpace(item))
	}
	return strings.TrimSpace(b.String())
}

func blankToPlaceholder(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(empty)"
	}
	return strings.TrimSpace(s)
}
