package types

import (
	"time"
)

// ProcessingResult contains the result of image processing
type ProcessingResult struct {
	ID       string            `json:"id"`
	Vector   []float32         `json:"vector"`
	Metadata map[string]string `json:"metadata"`
	Created  time.Time         `json:"created"`
} 