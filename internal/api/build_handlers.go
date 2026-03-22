package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/plate-platform/flows-api/internal/database"
	"github.com/plate-platform/flows-api/internal/models"
	"github.com/plate-platform/flows-api/internal/services"
)

// Build Handlers

type CreateBuildRequest struct {
	Body struct {
		RepositoryID uint   `json:"repository_id" minimum:"1" doc:"Repository ID"`
		Name         string `json:"name" minLength:"1" maxLength:"100" doc:"Build name (must be unique)"`
		ImageTag     string `json:"image_tag" minLength:"1" doc:"Target image tag (e.g., harbor.local:30002/library/my-app)"`
		Branch       string `json:"branch,omitempty" doc:"Git branch (default: repo's default branch)"`
		SubPath      string `json:"sub_path,omitempty" doc:"Path within repo for monorepos"`
		BuilderName  string `json:"builder_name,omitempty" doc:"kpack ClusterBuilder name (default: 'default')"`
		Env          string `json:"env,omitempty" doc:"Environment variables as JSON object"`
		CacheSize    string `json:"cache_size,omitempty" doc:"Build cache size (default: 2G)"`
	}
}

type BuildResponse struct {
	Body models.Build
}

type ListBuildsInput struct {
	RepositoryID uint `query:"repository_id" doc:"Filter by repository ID"`
}

type ListBuildsResponse struct {
	Body []models.Build
}

type ListAvailableAppsResponse struct {
	Body []models.AvailableApp
}

func RegisterBuildHandlers(api huma.API, db *database.GormDB, buildService *services.BuildService) {
	// Create build
	huma.Register(api, huma.Operation{
		OperationID: "create-build",
		Method:      http.MethodPost,
		Path:        "/api/v1/builds",
		Summary:     "Create build configuration",
		Description: "Create a new build configuration that uses kpack to build container images",
		Tags:        []string{"Builds"},
	}, func(ctx context.Context, input *CreateBuildRequest) (*BuildResponse, error) {
		buildConfig := models.Build{
			Name:        input.Body.Name,
			ImageTag:    input.Body.ImageTag,
			Branch:      input.Body.Branch,
			SubPath:     input.Body.SubPath,
			BuilderName: input.Body.BuilderName,
			Env:         input.Body.Env,
			CacheSize:   input.Body.CacheSize,
		}

		build, err := buildService.CreateBuildFromRepository(ctx, input.Body.RepositoryID, buildConfig)
		if err != nil {
			return nil, huma.Error500InternalServerError("Failed to create build", err)
		}

		return &BuildResponse{Body: *build}, nil
	})

	// List builds
	huma.Register(api, huma.Operation{
		OperationID: "list-builds",
		Method:      http.MethodGet,
		Path:        "/api/v1/builds",
		Summary:     "List builds",
		Description: "List all build configurations",
		Tags:        []string{"Builds"},
	}, func(ctx context.Context, input *ListBuildsInput) (*ListBuildsResponse, error) {
		var repoID *uint
		if input.RepositoryID > 0 {
			repoID = &input.RepositoryID
		}

		builds, err := db.ListBuilds(repoID)
		if err != nil {
			return nil, huma.Error500InternalServerError("Failed to list builds", err)
		}

		return &ListBuildsResponse{Body: builds}, nil
	})

	// Get build with status
	huma.Register(api, huma.Operation{
		OperationID: "get-build",
		Method:      http.MethodGet,
		Path:        "/api/v1/builds/{id}",
		Summary:     "Get build details",
		Description: "Get build configuration and current status from kpack",
		Tags:        []string{"Builds"},
	}, func(ctx context.Context, input *struct {
		ID uint `path:"id"`
	}) (*BuildResponse, error) {
		build, err := buildService.GetBuildStatus(ctx, input.ID)
		if err != nil {
			return nil, huma.Error404NotFound("Build not found", err)
		}

		return &BuildResponse{Body: *build}, nil
	})

	// Trigger build
	huma.Register(api, huma.Operation{
		OperationID: "trigger-build",
		Method:      http.MethodPost,
		Path:        "/api/v1/builds/{id}/trigger",
		Summary:     "Trigger build",
		Description: "Manually trigger a rebuild",
		Tags:        []string{"Builds"},
	}, func(ctx context.Context, input *struct {
		ID uint `path:"id"`
	}) (*BuildResponse, error) {
		if err := buildService.TriggerBuild(ctx, input.ID); err != nil {
			return nil, huma.Error500InternalServerError("Failed to trigger build", err)
		}

		build, err := buildService.GetBuildStatus(ctx, input.ID)
		if err != nil {
			return nil, huma.Error500InternalServerError("Build triggered but failed to fetch status", err)
		}

		return &BuildResponse{Body: *build}, nil
	})

	// Delete build
	huma.Register(api, huma.Operation{
		OperationID: "delete-build",
		Method:      http.MethodDelete,
		Path:        "/api/v1/builds/{id}",
		Summary:     "Delete build",
		Description: "Delete build configuration and associated kpack Image resource",
		Tags:        []string{"Builds"},
	}, func(ctx context.Context, input *struct {
		ID uint `path:"id"`
	}) (*struct{}, error) {
		if err := buildService.DeleteBuild(ctx, input.ID); err != nil {
			return nil, huma.Error500InternalServerError("Failed to delete build", err)
		}

		return &struct{}{}, nil
	})

	// List available apps (for Workloads integration)
	huma.Register(api, huma.Operation{
		OperationID: "list-available-apps",
		Method:      http.MethodGet,
		Path:        "/api/v1/available-apps",
		Summary:     "List available apps",
		Description: "List all successfully built applications ready for deployment",
		Tags:        []string{"Apps"},
	}, func(ctx context.Context, input *struct{}) (*ListAvailableAppsResponse, error) {
		apps, err := db.GetAvailableApps()
		if err != nil {
			return nil, huma.Error500InternalServerError("Failed to list available apps", err)
		}

		return &ListAvailableAppsResponse{Body: apps}, nil
	})

	// Sync all builds (admin endpoint)
	huma.Register(api, huma.Operation{
		OperationID: "sync-builds",
		Method:      http.MethodPost,
		Path:        "/api/v1/builds/sync",
		Summary:     "Sync all builds",
		Description: "Sync all build statuses with kpack (admin operation)",
		Tags:        []string{"Builds"},
	}, func(ctx context.Context, input *struct{}) (*struct{ Body struct{ Message string `json:"message"` } }, error) {
		if err := buildService.SyncAllBuilds(ctx); err != nil {
			return nil, huma.Error500InternalServerError("Failed to sync builds", err)
		}

		return &struct{ Body struct{ Message string `json:"message"` } }{
			Body: struct{ Message string `json:"message"` }{Message: "All builds synced successfully"},
		}, nil
	})
}
