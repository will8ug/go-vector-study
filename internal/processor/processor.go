package processor

import (
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"time"

	"io/picture-to-vector/internal/logger"
	"io/picture-to-vector/internal/milvus"
	"io/picture-to-vector/internal/types"
	"io/picture-to-vector/internal/vectorizer"

	"github.com/google/uuid"
)

// Processor handles image processing and vector storage
type Processor struct {
	vectorizer *vectorizer.Vectorizer
	milvus     *milvus.Client
}

// NewProcessor creates a new processor instance
func NewProcessor(vec *vectorizer.Vectorizer) (*Processor, error) {
	// Initialize Milvus client
	milvusClient, err := milvus.NewClient()
	if err != nil {
		return nil, fmt.Errorf("failed to create Milvus client: %w", err)
	}

	return &Processor{
		vectorizer: vec,
		milvus:     milvusClient,
	}, nil
}

// ProcessImage processes an image file and stores the vector in Milvus
func (p *Processor) ProcessImage(imagePath string, metadata map[string]string) (*types.ProcessingResult, error) {
	// Load image
	img, err := p.loadImage(imagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load image: %w", err)
	}

	// Convert to vector
	vector, err := p.vectorizer.Vectorize(img)
	if err != nil {
		return nil, fmt.Errorf("failed to vectorize image: %w", err)
	}

	// Create result
	result := &types.ProcessingResult{
		ID:       uuid.New().String(),
		Vector:   vector,
		Metadata: metadata,
		Created:  time.Now(),
	}

	// Store in Milvus
	if err := p.milvus.InsertVector(result.ID, vector, metadata); err != nil {
		return nil, fmt.Errorf("failed to store vector in Milvus: %w", err)
	}

	logger.Log.Infof("Successfully processed and stored vector with ID: %s", result.ID)
	return result, nil
}

// loadImage loads an image from file
func (p *Processor) loadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open image file: %w", err)
	}
	defer file.Close()

	img, err := jpeg.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode JPEG image: %w", err)
	}

	return img, nil
}

// SearchSimilar searches for similar vectors
func (p *Processor) SearchSimilar(vector []float32, limit int) ([]types.ProcessingResult, error) {
	results, err := p.milvus.SearchSimilar(vector, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search similar vectors: %w", err)
	}

	return results, nil
}

// GetVector retrieves a vector by ID
func (p *Processor) GetVector(id string) (*types.ProcessingResult, error) {
	result, err := p.milvus.GetVector(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get vector: %w", err)
	}

	return result, nil
} 