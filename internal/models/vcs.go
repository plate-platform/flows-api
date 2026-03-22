package models

import (
	"time"

	"gorm.io/gorm"
)

// VCSProvider represents a version control system integration
type VCSProvider struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"uniqueIndex;not null"` // e.g., "github-main", "bitbucket-team"
	Type        string    `json:"type" gorm:"not null"`             // github, bitbucket, gitlab
	BaseURL     string    `json:"base_url"`                         // Custom instance URL (for enterprise)
	AccessToken string    `json:"-" gorm:"not null"`                // Encrypted, never sent to client
	Username    string    `json:"username,omitempty"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Repositories []Repository `json:"repositories,omitempty" gorm:"foreignKey:VCSProviderID"`
}

// Repository represents an imported source code repository
type Repository struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	VCSProviderID uint      `json:"vcs_provider_id" gorm:"not null"`
	ExternalID    string    `json:"external_id"`           // VCS provider's repo ID
	Name          string    `json:"name" gorm:"not null"`  // repo name
	FullName      string    `json:"full_name"`             // owner/repo
	CloneURL      string    `json:"clone_url"`             // HTTPS clone URL
	SSHCloneURL   string    `json:"ssh_clone_url"`         // SSH clone URL
	DefaultBranch string    `json:"default_branch"`        // main, master, etc.
	Description   string    `json:"description"`
	IsPrivate     bool      `json:"is_private"`
	Language      string    `json:"language"`              // Primary language
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	VCSProvider VCSProvider `json:"vcs_provider,omitempty" gorm:"foreignKey:VCSProviderID"`
	Builds      []Build     `json:"builds,omitempty" gorm:"foreignKey:RepositoryID"`
}

// Build represents a container image build configuration using kpack
type Build struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	RepositoryID  uint      `json:"repository_id" gorm:"not null"`
	Name          string    `json:"name" gorm:"uniqueIndex;not null"` // Unique build name
	ImageTag      string    `json:"image_tag" gorm:"not null"`        // e.g., harbor.local:30002/library/my-app
	Branch        string    `json:"branch" gorm:"default:main"`
	SubPath       string    `json:"sub_path"`                         // Path within repo (for monorepos)
	BuilderName   string    `json:"builder_name"`                     // kpack ClusterBuilder name
	Env           string    `json:"env" gorm:"type:text"`             // JSON string of env vars
	CacheSize     string    `json:"cache_size" gorm:"default:2G"`
	Status        string    `json:"status"`                           // pending, building, succeeded, failed
	KpackImageName string   `json:"kpack_image_name"`                 // Name of the kpack Image resource
	LastBuildTime *time.Time `json:"last_build_time"`
	LastImage     string    `json:"last_image"`                       // Last successfully built image
	ErrorMessage  string    `json:"error_message" gorm:"type:text"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`

	Repository Repository `json:"repository,omitempty" gorm:"foreignKey:RepositoryID"`
	BuildRuns  []BuildRun `json:"build_runs,omitempty" gorm:"foreignKey:BuildID"`
}

// BuildRun represents an individual build execution
type BuildRun struct {
	ID            uint       `json:"id" gorm:"primaryKey"`
	BuildID       uint       `json:"build_id" gorm:"not null"`
	BuildNumber   int        `json:"build_number"`
	Status        string     `json:"status"` // pending, building, succeeded, failed
	Image         string     `json:"image"`  // Resulting image tag with digest
	Revision      string     `json:"revision"` // Git commit SHA
	StartedAt     *time.Time `json:"started_at"`
	CompletedAt   *time.Time `json:"completed_at"`
	ErrorMessage  string     `json:"error_message" gorm:"type:text"`
	PodName       string     `json:"pod_name"` // Build pod name for logs
	CreatedAt     time.Time  `json:"created_at"`

	Build Build `json:"build,omitempty" gorm:"foreignKey:BuildID"`
}

// ImageRegistry represents a container registry where images are stored
type ImageRegistry struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"uniqueIndex;not null"`
	URL       string    `json:"url" gorm:"not null"`
	Username  string    `json:"username"`
	Password  string    `json:"-"` // Encrypted, never sent to client
	IsDefault bool      `json:"is_default" gorm:"default:false"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AvailableApp represents a built application ready for deployment
// This is a view/DTO that combines Build info with deployment status
type AvailableApp struct {
	ID            uint       `json:"id"`
	Name          string     `json:"name"`
	Repository    string     `json:"repository"`
	RepositoryURL string     `json:"repository_url"`
	ImageTag      string     `json:"image_tag"`
	LastImage     string     `json:"last_image"`
	LastBuildTime *time.Time `json:"last_build_time"`
	Status        string     `json:"status"`
	Language      string     `json:"language,omitempty"`
	Description   string     `json:"description,omitempty"`
	// Deployment status from Workloads (optional, populated via integration)
	DeployedEnvironments []string `json:"deployed_environments,omitempty"`
	IsDeployed           bool     `json:"is_deployed"`
}
