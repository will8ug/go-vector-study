package main

import (
	"fmt"
	"os"

	"io/picture-to-vector/cmd"
	"io/picture-to-vector/internal/config"
	"io/picture-to-vector/internal/logger"

	"github.com/spf13/cobra"
)

func main() {
	// Initialize configuration
	if err := config.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logger.Init()

	// Create root command
	rootCmd := &cobra.Command{
		Use:   "picture-to-vector",
		Short: "Convert JPEG images to vectors and store in Milvus",
		Long: `A Go application that converts JPEG images to vector embeddings
and stores them in a Milvus vector database for similarity search.`,
	}

	// Add subcommands
	rootCmd.AddCommand(cmd.ProcessCmd)
	rootCmd.AddCommand(cmd.ServeCmd)

	// Execute the root command
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
} 