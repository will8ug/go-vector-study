package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"io/picture-to-vector/internal/config"
	"io/picture-to-vector/internal/logger"
	"io/picture-to-vector/internal/processor"
	"io/picture-to-vector/internal/vectorizer"

	"github.com/gorilla/mux"
)

// Server wraps the HTTP server
type Server struct {
	Router    *mux.Router
	processor *processor.Processor
}

// NewServer creates a new HTTP server
func NewServer() (*Server, error) {
	// Initialize vectorizer
	vec, err := vectorizer.NewVectorizer(config.AppConfig.Vector.Model, config.AppConfig.Vector.Dimension)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize vectorizer: %w", err)
	}

	// Initialize processor
	proc, err := processor.NewProcessor(vec)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize processor: %w", err)
	}

	// Create router
	router := mux.NewRouter()
	
	// Create server
	srv := &Server{
		Router:    router,
		processor: proc,
	}

	// Setup routes
	srv.setupRoutes()

	return srv, nil
}

// setupRoutes sets up the HTTP routes
func (s *Server) setupRoutes() {
	// Health check
	s.Router.HandleFunc("/health", s.healthHandler).Methods("GET")
	
	// Process image
	s.Router.HandleFunc("/process", s.processImageHandler).Methods("POST")
	
	// Get vector by ID
	s.Router.HandleFunc("/vector/{id}", s.getVectorHandler).Methods("GET")
	
	// Search similar vectors
	s.Router.HandleFunc("/search", s.searchSimilarHandler).Methods("POST")
}

// healthHandler handles health check requests
func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"service": "picture-to-vector",
	})
}

// processImageHandler handles image processing requests
func (s *Server) processImageHandler(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	// Get uploaded file
	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "No image file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file type
	ext := filepath.Ext(header.Filename)
	if ext != ".jpg" && ext != ".jpeg" {
		http.Error(w, "Only JPEG files are supported", http.StatusBadRequest)
		return
	}

	// Create temporary file
	tempFile, err := createTempFile(file, ext)
	if err != nil {
		logger.Log.Errorf("Failed to create temp file: %v", err)
		http.Error(w, "Failed to process image", http.StatusInternalServerError)
		return
	}
	defer tempFile.Close()

	// Process image
	metadata := map[string]string{
		"filename": header.Filename,
		"model":    config.AppConfig.Vector.Model,
	}

	result, err := s.processor.ProcessImage(tempFile.Name(), metadata)
	if err != nil {
		logger.Log.Errorf("Failed to process image: %v", err)
		http.Error(w, "Failed to process image", http.StatusInternalServerError)
		return
	}

	// Return result
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

// getVectorHandler handles vector retrieval requests
func (s *Server) getVectorHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	result, err := s.processor.GetVector(id)
	if err != nil {
		logger.Log.Errorf("Failed to get vector: %v", err)
		http.Error(w, "Vector not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

// searchSimilarHandler handles similarity search requests
func (s *Server) searchSimilarHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Vector []float32 `json:"vector"`
		Limit  int       `json:"limit"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.Limit <= 0 {
		request.Limit = 10
	}

	results, err := s.processor.SearchSimilar(request.Vector, request.Limit)
	if err != nil {
		logger.Log.Errorf("Failed to search similar vectors: %v", err)
		http.Error(w, "Failed to search vectors", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(results)
}

// createTempFile creates a temporary file from uploaded content
func createTempFile(file io.Reader, ext string) (*os.File, error) {
	tempFile, err := os.CreateTemp("", "upload-*"+ext)
	if err != nil {
		return nil, err
	}

	if _, err := io.Copy(tempFile, file); err != nil {
		tempFile.Close()
		os.Remove(tempFile.Name())
		return nil, err
	}

	return tempFile, nil
} 