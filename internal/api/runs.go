package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/plate-platform/flows-api/internal/models"
)

// Run request/response types
type ListRunsInput struct {
	WorkflowID string `query:"workflow_id" doc:"Filter by workflow ID"`
}

type ListRunsOutput struct {
	Body []models.WorkflowRun
}

type GetRunInput struct {
	ID string `path:"id" doc:"Run ID"`
}

type GetRunOutput struct {
	Body *models.WorkflowRun
}

type CancelRunInput struct {
	ID string `path:"id" doc:"Run ID"`
}

type CancelRunOutput struct {
	Body struct {
		Message string `json:"message"`
	}
}

func (s *Server) registerRunRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-runs",
		Method:      http.MethodGet,
		Path:        "/api/v1/runs",
		Summary:     "List workflow runs",
		Tags:        []string{"Runs"},
	}, func(ctx context.Context, input *ListRunsInput) (*ListRunsOutput, error) {
		runs, err := s.manager.ListRuns(input.WorkflowID)
		if err != nil {
			return nil, err
		}
		return &ListRunsOutput{Body: runs}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-run",
		Method:      http.MethodGet,
		Path:        "/api/v1/runs/{id}",
		Summary:     "Get run by ID",
		Tags:        []string{"Runs"},
	}, func(ctx context.Context, input *GetRunInput) (*GetRunOutput, error) {
		run, err := s.manager.GetRun(input.ID)
		if err != nil {
			return nil, err
		}
		return &GetRunOutput{Body: run}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "cancel-run",
		Method:      http.MethodPost,
		Path:        "/api/v1/runs/{id}/cancel",
		Summary:     "Cancel a running workflow",
		Tags:        []string{"Runs"},
	}, func(ctx context.Context, input *CancelRunInput) (*CancelRunOutput, error) {
		if err := s.manager.CancelRun(input.ID); err != nil {
			return nil, err
		}
		return &CancelRunOutput{Body: struct{ Message string `json:"message"` }{Message: "Run cancelled"}}, nil
	})
}
