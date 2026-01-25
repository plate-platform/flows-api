package models

import (
	"time"
)

// Pipeline represents a CI/CD pipeline configuration
type Pipeline struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	ProjectID   string            `json:"project_id"`
	Provider    string            `json:"provider"` // github_actions, gitlab_ci, jenkins, argocd
	Config      map[string]any    `json:"config,omitempty"`
	Triggers    []PipelineTrigger `json:"triggers,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// PipelineTrigger defines when a pipeline should be triggered
type PipelineTrigger struct {
	Type   string         `json:"type"` // push, pull_request, schedule, manual
	Config map[string]any `json:"config,omitempty"`
}

// Workflow represents a workflow definition
type Workflow struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	PipelineID  string         `json:"pipeline_id"`
	Steps       []WorkflowStep `json:"steps"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// WorkflowStep represents a step in a workflow
type WorkflowStep struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Type        string         `json:"type"` // build, test, deploy, custom
	Config      map[string]any `json:"config,omitempty"`
	DependsOn   []string       `json:"depends_on,omitempty"`
	Condition   string         `json:"condition,omitempty"`
	TimeoutMins int            `json:"timeout_mins,omitempty"`
}

// WorkflowRun represents an execution of a workflow
type WorkflowRun struct {
	ID         string          `json:"id"`
	WorkflowID string          `json:"workflow_id"`
	Status     RunStatus       `json:"status"`
	Trigger    string          `json:"trigger"` // manual, push, schedule, etc.
	StartedAt  time.Time       `json:"started_at"`
	FinishedAt *time.Time      `json:"finished_at,omitempty"`
	Steps      []WorkflowStep  `json:"steps,omitempty"`
	Logs       []RunLog        `json:"logs,omitempty"`
	Metadata   map[string]any  `json:"metadata,omitempty"`
}

// RunStatus represents the status of a workflow run
type RunStatus string

const (
	RunStatusPending   RunStatus = "pending"
	RunStatusRunning   RunStatus = "running"
	RunStatusSucceeded RunStatus = "succeeded"
	RunStatusFailed    RunStatus = "failed"
	RunStatusCancelled RunStatus = "cancelled"
)

// RunLog represents a log entry from a workflow run
type RunLog struct {
	Timestamp time.Time `json:"timestamp"`
	StepID    string    `json:"step_id,omitempty"`
	Level     string    `json:"level"` // info, warn, error
	Message   string    `json:"message"`
}

// Deployment represents a deployment record
type Deployment struct {
	ID            string         `json:"id"`
	WorkflowRunID string         `json:"workflow_run_id,omitempty"`
	Environment   string         `json:"environment"`
	Version       string         `json:"version"`
	Status        RunStatus      `json:"status"`
	StartedAt     time.Time      `json:"started_at"`
	FinishedAt    *time.Time     `json:"finished_at,omitempty"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}
