package harness

import "time"

type ToolCall struct {
	Tool   string         `json:"tool"`
	Args   map[string]any `json:"args"`
	Reason string         `json:"reason,omitempty"`
}

type ActorDecision struct {
	SituationAssessment string     `json:"situation_assessment"`
	UpdatedPlan         []string   `json:"updated_plan"`
	Actions             []ToolCall `json:"actions"`
	Done                bool       `json:"done"`
	FinalAnswer         string     `json:"final_answer"`
}

type ReviewReport struct {
	ProgressAssessment string   `json:"progress_assessment"`
	DoneItems          []string `json:"done_items"`
	MissingItems       []string `json:"missing_items"`
	Risks              []string `json:"risks"`
	NextPriority       string   `json:"next_priority"`
	RevisedPlan        []string `json:"revised_plan"`
	UpdatedTodo        []string `json:"updated_todo"`
	ShouldSummarize    bool     `json:"should_summarize"`
}

type SummaryReport struct {
	RollingSummary string   `json:"rolling_summary"`
	CarryOverPlan  []string `json:"carry_over_plan"`
	CarryOverTodo  []string `json:"carry_over_todo"`
}

type Event struct {
	Timestamp time.Time `json:"timestamp"`
	Step      int       `json:"step"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title,omitempty"`
	Content   string    `json:"content"`
	Tool      string    `json:"tool,omitempty"`
	OK        bool      `json:"ok,omitempty"`
	Artifact  string    `json:"artifact,omitempty"`
}

type State struct {
	Objective           string    `json:"objective"`
	Step                int       `json:"step"`
	Plan                []string  `json:"plan"`
	Todo                []string  `json:"todo"`
	RollingSummary      string    `json:"rolling_summary"`
	RecentEvents        []Event   `json:"recent_events"`
	Completed           bool      `json:"completed"`
	FinalAnswer         string    `json:"final_answer"`
	StartedAt           time.Time `json:"started_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
}

type RunResult struct {
	State *State
}
