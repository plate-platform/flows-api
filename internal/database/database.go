package database

import (
	"github.com/plate-platform/flows-api/internal/models"
)

// Database interface for flows service
type Database interface {
	// Pipelines
	ListPipelines(projectID string) ([]models.Pipeline, error)
	GetPipeline(id string) (*models.Pipeline, error)
	CreatePipeline(pipeline *models.Pipeline) error
	UpdatePipeline(pipeline *models.Pipeline) error
	DeletePipeline(id string) error

	// Workflows
	ListWorkflows(pipelineID string) ([]models.Workflow, error)
	GetWorkflow(id string) (*models.Workflow, error)
	CreateWorkflow(workflow *models.Workflow) error
	UpdateWorkflow(workflow *models.Workflow) error
	DeleteWorkflow(id string) error

	// Runs
	ListRuns(workflowID string) ([]models.WorkflowRun, error)
	GetRun(id string) (*models.WorkflowRun, error)
	CreateRun(run *models.WorkflowRun) error
	UpdateRun(run *models.WorkflowRun) error

	// Deployments
	ListDeployments(environment string) ([]models.Deployment, error)
	GetDeployment(id string) (*models.Deployment, error)
	CreateDeployment(deployment *models.Deployment) error
	UpdateDeployment(deployment *models.Deployment) error
}
