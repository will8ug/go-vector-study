package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"io/picture-to-vector/internal/config"
	"io/picture-to-vector/internal/logger"
	"io/picture-to-vector/internal/processor"
	"io/picture-to-vector/internal/vectorizer"

	"github.com/spf13/cobra"
)

var ProcessCmd = &cobra.Command{
	Use:   "process [image-path]",
	Short: "Process a JPEG image and store its vector in Milvus",
	Long: `Convert a JPEG image to a vector embedding and store it in Milvus.
The image will be processed using a pre-trained model to extract features.`,
	Args: cobra.ExactArgs(1),
	RunE: runProcess,
}

func runProcess(cmd *cobra.Command, args []string) error {
	imagePath := args[0]
	
	// Validate file exists and is a JPEG
	if err := validateImageFile(imagePath); err != nil {
		return fmt.Errorf("invalid image file: %w", err)
	}

	logger.Log.Infof("Processing image: %s", imagePath)

	// Initialize vectorizer
	vec, err := vectorizer.NewVectorizer(config.AppConfig.Vector.Model, config.AppConfig.Vector.Dimension)
	if err != nil {
		return fmt.Errorf("failed to initialize vectorizer: %w", err)
	}

	// Initialize processor
	proc, err := processor.NewProcessor(vec)
	if err != nil {
		return fmt.Errorf("failed to initialize processor: %w", err)
	}

	// Process the image
	metadata := map[string]string{
		"filename": filepath.Base(imagePath),
		"filepath": imagePath,
		"model":    config.AppConfig.Vector.Model,
	}

	result, err := proc.ProcessImage(imagePath, metadata)
	if err != nil {
		return fmt.Errorf("failed to process image: %w", err)
	}

	logger.Log.Infof("Successfully processed image. Vector ID: %s", result.ID)
	logger.Log.Infof("Vector dimension: %d", len(result.Vector))
	
	return nil
}

func validateImageFile(path string) error {
	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("file does not exist: %s", path)
	}

	// Check file extension
	ext := filepath.Ext(path)
	if ext != ".jpg" && ext != ".jpeg" {
		return fmt.Errorf("unsupported file format: %s. Only JPEG files are supported", ext)
	}

	return nil
} 