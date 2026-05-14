package api

import (
	"os"
	"path/filepath"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"github.com/plate-platform/flows-api/internal/config"
	"github.com/plate-platform/flows-api/internal/database"
	"github.com/plate-platform/flows-api/internal/services"
	"github.com/plate-platform/plate-auth-common/auth"
	"github.com/plate-platform/plate-auth-common/permissions"
)

type Server struct {
	config       *config.Config
	manager      *services.Manager
	db           *database.GormDB
	buildService *services.BuildService
	router       *gin.Engine
	api          huma.API
}

func NewServer(cfg *config.Config, manager *services.Manager, db *database.GormDB, buildService *services.BuildService) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())

	// Authentication middleware
	if cfg.Auth.Enabled {
		authConfig := auth.Config{
			Enabled:    cfg.Auth.Enabled,
			Provider:   auth.ProviderType(cfg.Auth.Provider),
			JWKSURL:    cfg.Auth.JWKSURL,
			Issuer:     cfg.Auth.Issuer,
			Audience:   cfg.Auth.Audience,
			HMACSecret: cfg.Auth.HMACSecret,
			SkipVerify: cfg.Auth.SkipVerify,
			SkipPaths:  []string{"/health", "/metrics"},
		}
		authMiddleware, err := auth.NewMiddleware(authConfig)
		if err != nil {
			panic("Failed to initialize auth middleware: " + err.Error())
		}
		router.Use(authMiddleware)

		// Initialize permissions system
		var permManager *permissions.PermissionManager
		var permErr error

		permManager, permErr = permissions.LoadFromEnv()
		if permErr != nil {
			// Try loading from file
			permFile := os.Getenv("PERMISSIONS_CONFIG_FILE")
			if permFile == "" {
				possiblePaths := []string{
					"permissions.yaml",
					"/etc/plate/permissions.yaml",
					filepath.Join(os.Getenv("HOME"), ".plate", "permissions.yaml"),
				}
				for _, p := range possiblePaths {
					if _, err := os.Stat(p); err == nil {
						permFile = p
						break
					}
				}
			}
			if permFile != "" {
				permManager, permErr = permissions.LoadFromFile(permFile)
				if permErr != nil {
					gin.DefaultWriter.Write([]byte("Warning: Failed to load permissions config: " + permErr.Error() + "\n"))
					permManager = permissions.GetDefault()
				}
			} else {
				permManager = permissions.GetDefault()
			}
		}

		// Add permission middleware
		router.Use(permissions.PermissionMiddleware(permManager))
	}

	s := &Server{
		config:       cfg,
		manager:      manager,
		db:           db,
		buildService: buildService,
		router:       router,
	}

	s.setupRoutes()
	return s
}

func (s *Server) Router() *gin.Engine {
	return s.router
}

func (s *Server) setupRoutes() {
	// Health check
	s.router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "flows"})
	})

	// Permissions endpoints
	s.router.GET("/api/v1/permissions", permissions.PermissionsHandler())
	s.router.GET("/api/v1/permissions/can", permissions.CanHandler())

	// Create Huma API
	s.api = humagin.New(s.router, huma.DefaultConfig("Flows API", "1.0.0"))

	huma.Register(s.api, huma.Operation{
		OperationID: "get-features",
		Method:      "GET",
		Path:        "/api/v1/features",
		Summary:     "Get Features",
		Description: "Returns feature flags and tier information for this service",
		Tags:        []string{"Features"},
	}, s.HumaGetFeatures)

	// Register VCS and Build routes
	RegisterVCSProviderHandlers(s.api, s.db)
	RegisterRepositoryHandlers(s.api, s.db)
	RegisterBuildHandlers(s.api, s.db, s.buildService)

	// Register routes (if they exist)
	// s.registerPipelineRoutes(s.api)
	// s.registerWorkflowRoutes(s.api)
	// s.registerPipelineRoutes(s.api)
	s.registerWorkflowRoutes(s.api)
	s.registerRunRoutes(s.api)
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	}
}
