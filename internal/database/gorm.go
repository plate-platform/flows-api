package database

import (
	"fmt"

	"github.com/plate-platform/flows-api/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// GormDB implements the Database interface using GORM
type GormDB struct {
	db *gorm.DB
}

// NewGormDB creates a new GORM database connection
func NewGormDB(dbPath string) (*GormDB, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Auto-migrate models
	if err := db.AutoMigrate(
		&models.VCSProvider{},
		&models.Repository{},
		&models.Build{},
		&models.BuildRun{},
		&models.ImageRegistry{},
	); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return &GormDB{db: db}, nil
}

// VCS Provider methods

func (g *GormDB) ListVCSProviders() ([]models.VCSProvider, error) {
	var providers []models.VCSProvider
	if err := g.db.Find(&providers).Error; err != nil {
		return nil, err
	}
	return providers, nil
}

func (g *GormDB) GetVCSProvider(id uint) (*models.VCSProvider, error) {
	var provider models.VCSProvider
	if err := g.db.First(&provider, id).Error; err != nil {
		return nil, err
	}
	return &provider, nil
}

func (g *GormDB) CreateVCSProvider(provider *models.VCSProvider) error {
	return g.db.Create(provider).Error
}

func (g *GormDB) UpdateVCSProvider(provider *models.VCSProvider) error {
	return g.db.Save(provider).Error
}

func (g *GormDB) DeleteVCSProvider(id uint) error {
	return g.db.Delete(&models.VCSProvider{}, id).Error
}

// Repository methods

func (g *GormDB) ListRepositories(vcsProviderID *uint) ([]models.Repository, error) {
	var repos []models.Repository
	query := g.db.Preload("VCSProvider")
	if vcsProviderID != nil {
		query = query.Where("vcs_provider_id = ?", *vcsProviderID)
	}
	if err := query.Find(&repos).Error; err != nil {
		return nil, err
	}
	return repos, nil
}

func (g *GormDB) GetRepository(id uint) (*models.Repository, error) {
	var repo models.Repository
	if err := g.db.Preload("VCSProvider").First(&repo, id).Error; err != nil {
		return nil, err
	}
	return &repo, nil
}

func (g *GormDB) CreateRepository(repo *models.Repository) error {
	return g.db.Create(repo).Error
}

func (g *GormDB) UpdateRepository(repo *models.Repository) error {
	return g.db.Save(repo).Error
}

func (g *GormDB) DeleteRepository(id uint) error {
	return g.db.Delete(&models.Repository{}, id).Error
}

// Build methods

func (g *GormDB) ListBuilds(repositoryID *uint) ([]models.Build, error) {
	var builds []models.Build
	query := g.db.Preload("Repository").Preload("Repository.VCSProvider")
	if repositoryID != nil {
		query = query.Where("repository_id = ?", *repositoryID)
	}
	if err := query.Find(&builds).Error; err != nil {
		return nil, err
	}
	return builds, nil
}

func (g *GormDB) GetBuild(id uint) (*models.Build, error) {
	var build models.Build
	if err := g.db.Preload("Repository").Preload("Repository.VCSProvider").First(&build, id).Error; err != nil {
		return nil, err
	}
	return &build, nil
}

func (g *GormDB) GetBuildByName(name string) (*models.Build, error) {
	var build models.Build
	if err := g.db.Preload("Repository").Preload("Repository.VCSProvider").Where("name = ?", name).First(&build).Error; err != nil {
		return nil, err
	}
	return &build, nil
}

func (g *GormDB) CreateBuild(build *models.Build) error {
	return g.db.Create(build).Error
}

func (g *GormDB) UpdateBuild(build *models.Build) error {
	return g.db.Save(build).Error
}

func (g *GormDB) DeleteBuild(id uint) error {
	return g.db.Delete(&models.Build{}, id).Error
}

// BuildRun methods

func (g *GormDB) ListBuildRuns(buildID uint) ([]models.BuildRun, error) {
	var runs []models.BuildRun
	if err := g.db.Where("build_id = ?", buildID).Order("build_number DESC").Find(&runs).Error; err != nil {
		return nil, err
	}
	return runs, nil
}

func (g *GormDB) GetBuildRun(id uint) (*models.BuildRun, error) {
	var run models.BuildRun
	if err := g.db.Preload("Build").First(&run, id).Error; err != nil {
		return nil, err
	}
	return &run, nil
}

func (g *GormDB) CreateBuildRun(run *models.BuildRun) error {
	return g.db.Create(run).Error
}

func (g *GormDB) UpdateBuildRun(run *models.BuildRun) error {
	return g.db.Save(run).Error
}

// Image Registry methods

func (g *GormDB) ListImageRegistries() ([]models.ImageRegistry, error) {
	var registries []models.ImageRegistry
	if err := g.db.Find(&registries).Error; err != nil {
		return nil, err
	}
	return registries, nil
}

func (g *GormDB) GetImageRegistry(id uint) (*models.ImageRegistry, error) {
	var registry models.ImageRegistry
	if err := g.db.First(&registry, id).Error; err != nil {
		return nil, err
	}
	return &registry, nil
}

func (g *GormDB) GetDefaultImageRegistry() (*models.ImageRegistry, error) {
	var registry models.ImageRegistry
	if err := g.db.Where("is_default = ?", true).First(&registry).Error; err != nil {
		return nil, err
	}
	return &registry, nil
}

func (g *GormDB) CreateImageRegistry(registry *models.ImageRegistry) error {
	return g.db.Create(registry).Error
}

func (g *GormDB) UpdateImageRegistry(registry *models.ImageRegistry) error {
	return g.db.Save(registry).Error
}

func (g *GormDB) DeleteImageRegistry(id uint) error {
	return g.db.Delete(&models.ImageRegistry{}, id).Error
}

// Get available apps (builds that have succeeded)
func (g *GormDB) GetAvailableApps() ([]models.AvailableApp, error) {
	var builds []models.Build
	if err := g.db.Preload("Repository").Preload("Repository.VCSProvider").
		Where("status = ? AND last_image != ?", "succeeded", "").
		Find(&builds).Error; err != nil {
		// Return empty list instead of error - no builds is not an error condition
		return []models.AvailableApp{}, nil
	}

	// If no builds found, return empty list
	if len(builds) == 0 {
		return []models.AvailableApp{}, nil
	}

	apps := make([]models.AvailableApp, len(builds))
	for i, build := range builds {
		apps[i] = models.AvailableApp{
			ID:            build.ID,
			Name:          build.Name,
			Repository:    build.Repository.FullName,
			RepositoryURL: build.Repository.CloneURL,
			ImageTag:      build.ImageTag,
			LastImage:     build.LastImage,
			LastBuildTime: build.LastBuildTime,
			Status:        build.Status,
			Language:      build.Repository.Language,
			Description:   build.Repository.Description,
		}
	}

	return apps, nil
}
