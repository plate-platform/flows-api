package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/plate-platform/flows-api/internal/models"
)

// Workflow request/response types
type ListWorkflowsInput struct {
	PipelineID string `query:"pipeline_id" doc:"Filter by pipeline ID"`
}

type ListWorkflowsOutput struct {
	Body []models.Workflow
}

type GetWorkflowInput struct {
	ID string `path:"id" doc:"Workflow ID"`
}

type GetWorkflowOutput struct {
	Body *models.Workflow
}

type CreateWorkflowInput struct {
	Body struct {
		Name        string               `json:"name" required:"true"`
		Description string               `json:"description"`
		PipelineID  string               `json:"pipeline_id" required:"true"`
		Steps       []models.WorkflowStep `json:"steps"`
	}
}

type CreateWorkflowOutput struct {
	Body *models.Workflow
}

type TriggerWorkflowInput struct {
	ID   string `path:"id" doc:"Workflow ID"`
	Body struct {
		Trigger  string         `json:"trigger" default:"manual"`
		Metadata map[string]any `json:"metadata"`
	}
}

type TriggerWorkflowOutput struct {
	Body *models.WorkflowRun
}

func (s *Server) registerWorkflowRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-workflows",
		Method:      http.MethodGet,
		Path:        "/api/v1/workflows",
		Summary:     "List all workflows",
		Tags:        []string{"Workflows"},
	}, func(ctx context.Context, input *ListWorkflowsInput) (*ListWorkflowsOutput, error) {
		workflows, err := s.manager.ListWorkflows(input.PipelineID)
		if err != nil {
			return nil, err
		}
		return &ListWorkflowsOutput{Body: workflows}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-workflow",
		Method:      http.MethodGet,
		Path:        "/api/v1/workflows/{id}",
		Summary:     "Get workflow by ID",
		Tags:        []string{"Workflows"},
	}, func(ctx context.Context, input *GetWorkflowInput) (*GetWorkflowOutput, error) {
		workflow, err := s.manager.GetWorkflow(input.ID)
		if err != nil {
			return nil, err
		}
		return &GetWorkflowOutput{Body: workflow}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "create-workflow",
		Method:      http.MethodPost,
		Path:        "/api/v1/workflows",
		Summary:     "Create a new workflow",
		Tags:        []string{"Workflows"},
	}, func(ctx context.Context, input *CreateWorkflowInput) (*CreateWorkflowOutput, error) {
		workflow := &models.Workflow{
			Name:        input.Body.Name,
			Description: input.Body.Description,
			PipelineID:  input.Body.PipelineID,
			Steps:       input.Body.Steps,
		}
		if err := s.manager.CreateWorkflow(workflow); err != nil {
			return nil, err
		}
		return &CreateWorkflowOutput{Body: workflow}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "trigger-workflow",
		Method:      http.MethodPost,
		Path:        "/api/v1/workflows/{id}/run",
		Summary:     "Trigger a workflow run",
		Tags:        []string{"Workflows"},
	}, func(ctx context.Context, input *TriggerWorkflowInput) (*TriggerWorkflowOutput, error) {
		run, err := s.manager.TriggerWorkflow(input.ID, input.Body.Trigger)
		if err != nil {
			return nil, err
		}
		return &TriggerWorkflowOutput{Body: run}, nil
	})
}
