package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/plate-platform/flows-api/internal/models"
)

// Pipeline request/response types
type ListPipelinesInput struct {
	ProjectID string `query:"project_id" doc:"Filter by project ID"`
}

type ListPipelinesOutput struct {
	Body []models.Pipeline
}

type GetPipelineInput struct {
	ID string `path:"id" doc:"Pipeline ID"`
}

type GetPipelineOutput struct {
	Body *models.Pipeline
}

type CreatePipelineInput struct {
	Body struct {
		Name        string                  `json:"name" required:"true"`
		Description string                  `json:"description"`
		ProjectID   string                  `json:"project_id" required:"true"`
		Provider    string                  `json:"provider" required:"true"`
		Config      map[string]any          `json:"config"`
		Triggers    []models.PipelineTrigger `json:"triggers"`
	}
}

type CreatePipelineOutput struct {
	Body *models.Pipeline
}

type UpdatePipelineInput struct {
	ID   string `path:"id" doc:"Pipeline ID"`
	Body struct {
		Name        string                  `json:"name"`
		Description string                  `json:"description"`
		Config      map[string]any          `json:"config"`
		Triggers    []models.PipelineTrigger `json:"triggers"`
	}
}

type UpdatePipelineOutput struct {
	Body *models.Pipeline
}

type DeletePipelineInput struct {
	ID string `path:"id" doc:"Pipeline ID"`
}

type DeletePipelineOutput struct {
	Body struct {
		Message string `json:"message"`
	}
}

func (s *Server) registerPipelineRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-pipelines",
		Method:      http.MethodGet,
		Path:        "/api/v1/pipelines",
		Summary:     "List all pipelines",
		Tags:        []string{"Pipelines"},
	}, func(ctx context.Context, input *ListPipelinesInput) (*ListPipelinesOutput, error) {
		pipelines, err := s.manager.ListPipelines(input.ProjectID)
		if err != nil {
			return nil, err
		}
		return &ListPipelinesOutput{Body: pipelines}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-pipeline",
		Method:      http.MethodGet,
		Path:        "/api/v1/pipelines/{id}",
		Summary:     "Get pipeline by ID",
		Tags:        []string{"Pipelines"},
	}, func(ctx context.Context, input *GetPipelineInput) (*GetPipelineOutput, error) {
		pipeline, err := s.manager.GetPipeline(input.ID)
		if err != nil {
			return nil, err
		}
		return &GetPipelineOutput{Body: pipeline}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "create-pipeline",
		Method:      http.MethodPost,
		Path:        "/api/v1/pipelines",
		Summary:     "Create a new pipeline",
		Tags:        []string{"Pipelines"},
	}, func(ctx context.Context, input *CreatePipelineInput) (*CreatePipelineOutput, error) {
		pipeline := &models.Pipeline{
			Name:        input.Body.Name,
			Description: input.Body.Description,
			ProjectID:   input.Body.ProjectID,
			Provider:    input.Body.Provider,
			Config:      input.Body.Config,
			Triggers:    input.Body.Triggers,
		}
		if err := s.manager.CreatePipeline(pipeline); err != nil {
			return nil, err
		}
		return &CreatePipelineOutput{Body: pipeline}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "delete-pipeline",
		Method:      http.MethodDelete,
		Path:        "/api/v1/pipelines/{id}",
		Summary:     "Delete a pipeline",
		Tags:        []string{"Pipelines"},
	}, func(ctx context.Context, input *DeletePipelineInput) (*DeletePipelineOutput, error) {
		if err := s.manager.DeletePipeline(input.ID); err != nil {
			return nil, err
		}
		return &DeletePipelineOutput{Body: struct{ Message string `json:"message"` }{Message: "Pipeline deleted"}}, nil
	})
}
