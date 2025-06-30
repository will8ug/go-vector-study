package cmd

import (
	"fmt"
	"net/http"

	"io/vector-starter/internal/config"
	"io/vector-starter/internal/logger"
	"io/vector-starter/internal/server"

	"github.com/spf13/cobra"
)

var ServeCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the HTTP server for image processing",
	Long: `Start an HTTP server that accepts image uploads and processes them
into vectors stored in Milvus. The server provides REST API endpoints.`,
	RunE: runServe,
}

func runServe(cmd *cobra.Command, args []string) error {
	// Initialize server
	srv, err := server.NewServer()
	if err != nil {
		return fmt.Errorf("failed to initialize server: %w", err)
	}

	addr := fmt.Sprintf("%s:%d", config.AppConfig.Server.Host, config.AppConfig.Server.Port)
	logger.Log.Infof("Starting server on %s", addr)

	// Start server
	if err := http.ListenAndServe(addr, srv.Router); err != nil {
		return fmt.Errorf("server failed: %w", err)
	}

	return nil
} 