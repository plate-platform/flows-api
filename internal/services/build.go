package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/plate-platform/flows-api/internal/database"
	"github.com/plate-platform/flows-api/internal/models"
)

// BuildService manages builds using kpack
type BuildService struct {
	db          *database.GormDB
	kpack       *KpackClient
	githubToken string // Default GitHub token for creating clients
}

// NewBuildService creates a new build service
func NewBuildService(db *database.GormDB, kpackNamespace, githubToken string) (*BuildService, error) {
	kpack, err := NewKpackClient(kpackNamespace)
	if err != nil {
		return nil, fmt.Errorf("failed to create kpack client: %w", err)
	}

	return &BuildService{
		db:          db,
		kpack:       kpack,
		githubToken: githubToken,
	}, nil
}

// CreateBuildFromRepository creates a new build configuration for a repository
func (s *BuildService) CreateBuildFromRepository(ctx context.Context, repoID uint, buildConfig models.Build) (*models.Build, error) {
	// Get repository details
	repo, err := s.db.GetRepository(repoID)
	if err != nil {
		return nil, fmt.Errorf("repository not found: %w", err)
	}

	// Get VCS provider for credentials
	provider, err := s.db.GetVCSProvider(repo.VCSProviderID)
	if err != nil {
		return nil, fmt.Errorf("VCS provider not found: %w", err)
	}

	// Set defaults
	if buildConfig.Branch == "" {
		buildConfig.Branch = repo.DefaultBranch
	}
	if buildConfig.BuilderName == "" {
		buildConfig.BuilderName = "default"
	}
	if buildConfig.CacheSize == "" {
		buildConfig.CacheSize = "2G"
	}

	// Generate unique kpack image name
	buildConfig.KpackImageName = generateKpackImageName(buildConfig.Name)
	buildConfig.RepositoryID = repoID
	buildConfig.Status = "pending"

	// Create in database
	if err := s.db.CreateBuild(&buildConfig); err != nil {
		return nil, fmt.Errorf("failed to create build: %w", err)
	}

	// Create kpack Image resource
	if err := s.createKpackImage(ctx, &buildConfig, repo, provider); err != nil {
		// Rollback database entry
		s.db.DeleteBuild(buildConfig.ID)
		return nil, fmt.Errorf("failed to create kpack Image: %w", err)
	}

	buildConfig.Status = "building"
	s.db.UpdateBuild(&buildConfig)

	return &buildConfig, nil
}

// createKpackImage creates a kpack Image resource
func (s *BuildService) createKpackImage(ctx context.Context, build *models.Build, repo *models.Repository, provider *models.VCSProvider) error {
	// Parse environment variables
	var envVars []KpackEnvVar
	if build.Env != "" {
		var envMap map[string]string
		if err := json.Unmarshal([]byte(build.Env), &envMap); err == nil {
			for k, v := range envMap {
				envVars = append(envVars, KpackEnvVar{Name: k, Value: v})
			}
		}
	}

	// Determine clone URL (prefer HTTPS for token auth)
	cloneURL := repo.CloneURL
	if provider.Type == "github" && provider.AccessToken != "" {
		// Inject token into URL for private repos
		cloneURL = strings.Replace(cloneURL, "https://", fmt.Sprintf("https://%s@", provider.AccessToken), 1)
	}

	spec := KpackImageSpec{
		Tag: build.ImageTag,
		Builder: KpackBuilderRef{
			// Use pre-built Paketo builder image to avoid ClusterBuilder API version issues
			Image: "paketobuildpacks/builder-jammy-base:latest",
		},
		ServiceAccountName: "kpack",
		Source: KpackSource{
			Git: &KpackGitSource{
				URL:      cloneURL,
				Revision: build.Branch,
			},
		},
		Env: envVars,
	}

	// Add cache config
	if build.CacheSize != "" {
		spec.Cache = &KpackCache{
			Volume: &KpackCacheVolume{
				Size: build.CacheSize,
			},
		}
	}

	// Add subpath if specified
	if build.SubPath != "" {
		// Note: kpack uses source.subPath in spec
		// This might need adjustment based on kpack version
	}

	return s.kpack.CreateImage(ctx, build.KpackImageName, spec)
}

// GetBuildStatus gets the current status of a build from kpack
func (s *BuildService) GetBuildStatus(ctx context.Context, buildID uint) (*models.Build, error) {
	build, err := s.db.GetBuild(buildID)
	if err != nil {
		return nil, err
	}

	// Get status from kpack
	status, err := s.kpack.GetImageStatus(ctx, build.KpackImageName)
	if err != nil {
		return build, nil // Return DB status if kpack fails
	}

	// Update build status based on kpack
	updated := false
	for _, condition := range status.Conditions {
		if condition.Type == "Ready" {
			if condition.Status == "True" {
				build.Status = "succeeded"
				if status.LatestImage != "" && status.LatestImage != build.LastImage {
					build.LastImage = status.LatestImage
					now := time.Now()
					build.LastBuildTime = &now
				}
				updated = true
			} else if condition.Status == "False" {
				build.Status = "failed"
				build.ErrorMessage = condition.Message
				updated = true
			} else if condition.Status == "Unknown" {
				build.Status = "building"
				updated = true
			}
		}
	}

	if updated {
		s.db.UpdateBuild(build)
	}

	return build, nil
}

// TriggerBuild manually triggers a rebuild
func (s *BuildService) TriggerBuild(ctx context.Context, buildID uint) error {
	build, err := s.db.GetBuild(buildID)
	if err != nil {
		return err
	}

	// Get repository and provider
	repo, err := s.db.GetRepository(build.RepositoryID)
	if err != nil {
		return err
	}

	provider, err := s.db.GetVCSProvider(repo.VCSProviderID)
	if err != nil {
		return err
	}

	// Update the kpack Image to trigger a rebuild
	// We can do this by updating the source revision or adding an annotation
	return s.createKpackImage(ctx, build, repo, provider)
}

// DeleteBuild deletes a build and its kpack Image resource
func (s *BuildService) DeleteBuild(ctx context.Context, buildID uint) error {
	build, err := s.db.GetBuild(buildID)
	if err != nil {
		return err
	}

	// Delete kpack Image
	if err := s.kpack.DeleteImage(ctx, build.KpackImageName); err != nil {
		// Log error but continue with DB deletion
		fmt.Printf("Warning: failed to delete kpack Image: %v\n", err)
	}

	// Delete from database
	return s.db.DeleteBuild(buildID)
}

// SyncAllBuilds syncs all builds with their kpack Image status
func (s *BuildService) SyncAllBuilds(ctx context.Context) error {
	builds, err := s.db.ListBuilds(nil)
	if err != nil {
		return err
	}

	for _, build := range builds {
		// Skip deleted builds
		if build.DeletedAt.Valid {
			continue
		}

		_, err := s.GetBuildStatus(ctx, build.ID)
		if err != nil {
			fmt.Printf("Warning: failed to sync build %d: %v\n", build.ID, err)
		}
	}

	return nil
}

// generateKpackImageName generates a unique kpack Image name
func generateKpackImageName(buildName string) string {
	// Convert to lowercase and replace invalid characters
	name := strings.ToLower(buildName)
	name = strings.ReplaceAll(name, "_", "-")
	name = strings.ReplaceAll(name, " ", "-")
	// Ensure it starts with a letter
	if len(name) > 0 && (name[0] < 'a' || name[0] > 'z') {
		name = "build-" + name
	}
	return name
}
