package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/plate-platform/flows-api/internal/api"
	"github.com/plate-platform/flows-api/internal/config"
	"github.com/plate-platform/flows-api/internal/database"
	"github.com/plate-platform/flows-api/internal/services"
	"github.com/spf13/cobra"
)

var (
	configFile string
	port       int
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the Flows API server",
	Long:  `Start the Flows API server for CI/CD pipeline management and workflow orchestration.`,
	Run: func(cmd *cobra.Command, args []string) {
		runServer(cmd)
	},
}

func init() {
	serveCmd.Flags().StringVarP(&configFile, "config", "c", "config.yaml", "Config file path")
	serveCmd.Flags().IntVarP(&port, "port", "p", 0, "Server port (overrides config.yaml)")
}

func runServer(cmd *cobra.Command) {
	// Load configuration
	cfg, err := config.LoadConfig(configFile)
	if err != nil {
		fmt.Printf("Warning: Could not load config file %s: %v\n", configFile, err)
		cfg = config.DefaultConfig()
	}

	// Override port from flag if provided
	if cmd.Flags().Changed("port") {
		cfg.Server.Port = port
	}

	// Initialize database
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "flows.db"
	}
	
	db, err := database.NewGormDB(dbPath)
	if err != nil {
		fmt.Printf("Fatal: Failed to initialize database: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Database initialized: %s\n", dbPath)

	// Initialize build service
	kpackNamespace := os.Getenv("KPACK_NAMESPACE")
	if kpackNamespace == "" {
		kpackNamespace = "kpack"
	}
	
	githubToken := os.Getenv("GITHUB_TOKEN")
	
	buildService, err := services.NewBuildService(db, kpackNamespace, githubToken)
	if err != nil {
		fmt.Printf("Warning: Failed to initialize build service: %v\n", err)
		fmt.Println("Builds will not be available")
	} else {
		fmt.Printf("Build service initialized (kpack namespace: %s)\n", kpackNamespace)
	}

	// Initialize services
	serviceManager := services.NewManager(cfg)

	// Create and configure server
	server := api.NewServer(cfg, serviceManager, db, buildService)

	// Create HTTP server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	httpServer := &http.Server{
		Addr:    addr,
		Handler: server.Router(),
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		fmt.Println("\nShutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		httpServer.Shutdown(ctx)
	}()

	fmt.Printf("Flows Service started on port %d\n", cfg.Server.Port)
	fmt.Printf("API Documentation: http://localhost:%d/docs\n", cfg.Server.Port)
	
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Printf("Server error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Server exited")
}
