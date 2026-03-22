package api

import (
	"context"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/plate-platform/flows-api/internal/database"
	"github.com/plate-platform/flows-api/internal/models"
	"github.com/plate-platform/flows-api/internal/services"
)

// VCS Provider Handlers

type CreateVCSProviderRequest struct {
	Body struct {
		Name        string `json:"name" minLength:"1" maxLength:"100" doc:"Provider name (e.g., github-main)"`
		Type        string `json:"type" enum:"github,bitbucket,gitlab" doc:"VCS type"`
		BaseURL     string `json:"base_url,omitempty" doc:"Custom instance URL (for enterprise)"`
		AccessToken string `json:"access_token" minLength:"1" doc:"Access token for API"`
		Username    string `json:"username,omitempty" doc:"Username (optional)"`
	}
}

type VCSProviderResponse struct {
	Body models.VCSProvider
}

type ListVCSProvidersResponse struct {
	Body []models.VCSProvider
}

func RegisterVCSProviderHandlers(api huma.API, db *database.GormDB) {
	// Create VCS Provider
	huma.Register(api, huma.Operation{
		OperationID: "create-vcs-provider",
		Method:      http.MethodPost,
		Path:        "/api/v1/vcs-providers",
		Summary:     "Create VCS provider",
		Description: "Connect a new VCS provider (GitHub, Bitbucket, etc.)",
		Tags:        []string{"VCS"},
	}, func(ctx context.Context, input *CreateVCSProviderRequest) (*VCSProviderResponse, error) {
		provider := &models.VCSProvider{
			Name:        input.Body.Name,
			Type:        input.Body.Type,
			BaseURL:     input.Body.BaseURL,
			AccessToken: input.Body.AccessToken,
			Username:    input.Body.Username,
			IsActive:    true,
		}

		// Validate token
		if provider.Type == "github" {
			client := services.NewGitHubClient(provider.AccessToken, provider.BaseURL)
			user, err := client.ValidateToken(ctx)
			if err != nil {
				return nil, huma.Error401Unauthorized("Invalid GitHub token", err)
			}
			if provider.Username == "" {
				provider.Username = user.Login
			}
		}

		if err := db.CreateVCSProvider(provider); err != nil {
			return nil, huma.Error500InternalServerError("Failed to create provider", err)
		}

		return &VCSProviderResponse{Body: *provider}, nil
	})

	// List VCS Providers
	huma.Register(api, huma.Operation{
		OperationID: "list-vcs-providers",
		Method:      http.MethodGet,
		Path:        "/api/v1/vcs-providers",
		Summary:     "List VCS providers",
		Tags:        []string{"VCS"},
	}, func(ctx context.Context, input *struct{}) (*ListVCSProvidersResponse, error) {
		providers, err := db.ListVCSProviders()
		if err != nil {
			return nil, huma.Error500InternalServerError("Failed to list providers", err)
		}
		return &ListVCSProvidersResponse{Body: providers}, nil
	})

	// Delete VCS Provider
	huma.Register(api, huma.Operation{
		OperationID: "delete-vcs-provider",
		Method:      http.MethodDelete,
		Path:        "/api/v1/vcs-providers/{id}",
		Summary:     "Delete VCS provider",
		Tags:        []string{"VCS"},
	}, func(ctx context.Context, input *struct {
		ID uint `path:"id"`
	}) (*struct{}, error) {
		if err := db.DeleteVCSProvider(input.ID); err != nil {
			return nil, huma.Error500InternalServerError("Failed to delete provider", err)
		}
		return &struct{}{}, nil
	})
}

// Repository Handlers

type ListRepositoriesInput struct {
	ProviderID uint `query:"provider_id" doc:"Filter by VCS provider ID"`
}

type ListRepositoriesResponse struct {
	Body []models.Repository
}

type BrowseGitHubReposInput struct {
	ProviderID uint `query:"provider_id" required:"true" doc:"VCS provider ID"`
}

type BrowseGitHubReposResponse struct {
	Body []services.GitHubRepository
}

type ImportRepositoryRequest struct {
	Body struct {
		ProviderID uint   `json:"provider_id" minimum:"1" doc:"VCS provider ID"`
		ExternalID string `json:"external_id" doc:"Repository ID from VCS"`
		FullName   string `json:"full_name" minLength:"1" doc:"Repository full name (owner/repo)"`
	}
}

type RepositoryResponse struct {
	Body models.Repository
}

func RegisterRepositoryHandlers(api huma.API, db *database.GormDB) {
	// Browse GitHub repositories
	huma.Register(api, huma.Operation{
		OperationID: "browse-github-repos",
		Method:      http.MethodGet,
		Path:        "/api/v1/repositories/browse",
		Summary:     "Browse repositories from VCS",
		Description: "List available repositories from connected VCS provider",
		Tags:        []string{"Repositories"},
	}, func(ctx context.Context, input *BrowseGitHubReposInput) (*BrowseGitHubReposResponse, error) {
		provider, err := db.GetVCSProvider(input.ProviderID)
		if err != nil {
			return nil, huma.Error404NotFound("Provider not found", err)
		}

		if provider.Type == "github" {
			client := services.NewGitHubClient(provider.AccessToken, provider.BaseURL)
			repos, err := client.ListRepositories(ctx)
			if err != nil {
				return nil, huma.Error500InternalServerError("Failed to list repositories", err)
			}
			return &BrowseGitHubReposResponse{Body: repos}, nil
		}

		return nil, huma.Error400BadRequest("Unsupported VCS type")
	})

	// Import repository
	huma.Register(api, huma.Operation{
		OperationID: "import-repository",
		Method:      http.MethodPost,
		Path:        "/api/v1/repositories",
		Summary:     "Import repository",
		Description: "Import a repository from connected VCS provider",
		Tags:        []string{"Repositories"},
	}, func(ctx context.Context, input *ImportRepositoryRequest) (*RepositoryResponse, error) {
		provider, err := db.GetVCSProvider(input.Body.ProviderID)
		if err != nil {
			return nil, huma.Error404NotFound("Provider not found", err)
		}

		if provider.Type == "github" {
			client := services.NewGitHubClient(provider.AccessToken, provider.BaseURL)
			
			// Parse owner/repo
			parts := splitFullName(input.Body.FullName)
			if len(parts) != 2 {
				return nil, huma.Error400BadRequest("Invalid repository name format")
			}

			ghRepo, err := client.GetRepository(ctx, parts[0], parts[1])
			if err != nil {
				return nil, huma.Error500InternalServerError("Failed to fetch repository details", err)
			}

			repo := &models.Repository{
				VCSProviderID: input.Body.ProviderID,
				ExternalID:    fmt.Sprintf("%d", ghRepo.ID),
				Name:          ghRepo.Name,
				FullName:      ghRepo.FullName,
				CloneURL:      ghRepo.CloneURL,
				SSHCloneURL:   ghRepo.SSHURL,
				DefaultBranch: ghRepo.DefaultBranch,
				Description:   ghRepo.Description,
				IsPrivate:     ghRepo.Private,
				Language:      ghRepo.Language,
			}

			if err := db.CreateRepository(repo); err != nil {
				return nil, huma.Error500InternalServerError("Failed to import repository", err)
			}

			return &RepositoryResponse{Body: *repo}, nil
		}

		return nil, huma.Error400BadRequest("Unsupported VCS type")
	})

	// List imported repositories
	huma.Register(api, huma.Operation{
		OperationID: "list-repositories",
		Method:      http.MethodGet,
		Path:        "/api/v1/repositories",
		Summary:     "List imported repositories",
		Tags:        []string{"Repositories"},
	}, func(ctx context.Context, input *ListRepositoriesInput) (*ListRepositoriesResponse, error) {
		var providerID *uint
		if input.ProviderID > 0 {
			providerID = &input.ProviderID
		}

		repos, err := db.ListRepositories(providerID)
		if err != nil {
			return nil, huma.Error500InternalServerError("Failed to list repositories", err)
		}
		return &ListRepositoriesResponse{Body: repos}, nil
	})

	// Delete repository
	huma.Register(api, huma.Operation{
		OperationID: "delete-repository",
		Method:      http.MethodDelete,
		Path:        "/api/v1/repositories/{id}",
		Summary:     "Delete repository",
		Tags:        []string{"Repositories"},
	}, func(ctx context.Context, input *struct {
		ID uint `path:"id"`
	}) (*struct{}, error) {
		if err := db.DeleteRepository(input.ID); err != nil {
			return nil, huma.Error500InternalServerError("Failed to delete repository", err)
		}
		return &struct{}{}, nil
	})
}

func splitFullName(fullName string) []string {
	// Split owner/repo
	result := []string{}
	for i, part := range []rune(fullName) {
		if part == '/' {
			return []string{fullName[:i], fullName[i+1:]}
		}
	}
	return result
}
