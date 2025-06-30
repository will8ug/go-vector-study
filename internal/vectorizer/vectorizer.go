package vectorizer

import (
	"fmt"
	"image"
	"math/rand"

	"github.com/disintegration/imaging"
)

// Vectorizer converts images to vector embeddings
type Vectorizer struct {
	model     string
	dimension int
}

// NewVectorizer creates a new vectorizer instance
func NewVectorizer(model string, dimension int) (*Vectorizer, error) {
	if dimension <= 0 {
		return nil, fmt.Errorf("dimension must be positive")
	}

	return &Vectorizer{
		model:     model,
		dimension: dimension,
	}, nil
}

// Vectorize converts an image to a vector embedding
func (v *Vectorizer) Vectorize(img image.Image) ([]float32, error) {
	// Resize image to standard size for processing
	resized := imaging.Resize(img, 224, 224, imaging.Lanczos)
	
	// Convert to grayscale and normalize
	gray := imaging.Grayscale(resized)
	
	// Extract features (simplified implementation)
	// In a real implementation, you would use a pre-trained model
	// like ResNet, VGG, or a custom CNN
	vector := v.extractFeatures(gray)
	
	return vector, nil
}

// extractFeatures extracts features from the image
// This is a simplified implementation that generates random features
// In production, you would use a proper ML model
func (v *Vectorizer) extractFeatures(img image.Image) []float32 {
	vector := make([]float32, v.dimension)
	
	// Generate random features for demonstration
	// In reality, this would be the output of a neural network
	for i := 0; i < v.dimension; i++ {
		vector[i] = rand.Float32()
	}
	
	// Normalize the vector
	v.normalize(vector)
	
	return vector
}

// normalize normalizes a vector to unit length
func (v *Vectorizer) normalize(vector []float32) {
	var sum float32
	for _, val := range vector {
		sum += val * val
	}
	
	if sum > 0 {
		norm := float32(1.0 / float64(sum))
		for i := range vector {
			vector[i] *= norm
		}
	}
}

// GetDimension returns the vector dimension
func (v *Vectorizer) GetDimension() int {
	return v.dimension
}

// GetModel returns the model name
func (v *Vectorizer) GetModel() string {
	return v.model
} 