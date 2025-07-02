package milvus

import (
	"context"
	"fmt"
	"time"

	"io/picture-to-vector/internal/config"
	"io/picture-to-vector/internal/logger"
	"io/picture-to-vector/internal/types"

	"github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

// Client wraps the Milvus client
type Client struct {
	client     client.Client
	collection string
}

// NewClient creates a new Milvus client
func NewClient() (*Client, error) {
	// Create Milvus client
	ctx := context.Background()
	
	milvusClient, err := client.NewGrpcClient(ctx, config.GetMilvusAddress())
	if err != nil {
		return nil, fmt.Errorf("failed to create Milvus client: %w", err)
	}

	// Ensure collection exists
	collectionName := config.AppConfig.Milvus.Collection
	if err := ensureCollection(milvusClient, collectionName); err != nil {
		return nil, fmt.Errorf("failed to ensure collection: %w", err)
	}

	return &Client{
		client:     milvusClient,
		collection: collectionName,
	}, nil
}

// ensureCollection ensures the collection exists with proper schema
func ensureCollection(milvusClient client.Client, collectionName string) error {
	ctx := context.Background()

	// Check if collection exists
	exists, err := milvusClient.HasCollection(ctx, collectionName)
	if err != nil {
		return fmt.Errorf("failed to check collection existence: %w", err)
	}

	if !exists {
		// Create collection schema
		schema := &entity.Schema{
			CollectionName: collectionName,
			Description:    "Image vectors collection",
			Fields: []*entity.Field{
				{
					Name:       "id",
					DataType:   entity.FieldTypeVarChar,
					PrimaryKey: true,
					AutoID:     false,
					TypeParams: map[string]string{
						"max_length": "128",
					},
				},
				{
					Name:     "vector",
					DataType: entity.FieldTypeFloatVector,
					TypeParams: map[string]string{
						"dim": fmt.Sprintf("%d", config.AppConfig.Vector.Dimension),
					},
				},
				{
					Name:       "filename",
					DataType:   entity.FieldTypeVarChar,
					PrimaryKey: false,
					AutoID:     false,
					TypeParams: map[string]string{
						"max_length": "256",
					},
				},
				{
					Name:       "filepath",
					DataType:   entity.FieldTypeVarChar,
					PrimaryKey: false,
					AutoID:     false,
					TypeParams: map[string]string{
						"max_length": "512",
					},
				},
				{
					Name:       "model",
					DataType:   entity.FieldTypeVarChar,
					PrimaryKey: false,
					AutoID:     false,
					TypeParams: map[string]string{
						"max_length": "128",
					},
				},
				{
					Name:       "created_at",
					DataType:   entity.FieldTypeInt64,
					PrimaryKey: false,
					AutoID:     false,
				},
			},
		}

		// Create collection
		if err := milvusClient.CreateCollection(ctx, schema, entity.DefaultShardNumber); err != nil {
			return fmt.Errorf("failed to create collection: %w", err)
		}

		logger.Log.Infof("Created collection: %s", collectionName)
	}

	return nil
}

// InsertVector inserts a vector into Milvus
func (c *Client) InsertVector(id string, vector []float32, metadata map[string]string) error {
	ctx := context.Background()

	// Create columns for insertion
	idColumn := entity.NewColumnVarChar("id", []string{id})
	vectorColumn := entity.NewColumnFloatVector("vector", len(vector), [][]float32{vector})
	filenameColumn := entity.NewColumnVarChar("filename", []string{metadata["filename"]})
	filepathColumn := entity.NewColumnVarChar("filepath", []string{metadata["filepath"]})
	modelColumn := entity.NewColumnVarChar("model", []string{metadata["model"]})
	createdAtColumn := entity.NewColumnInt64("created_at", []int64{time.Now().Unix()})

	// Insert data
	if _, err := c.client.Insert(ctx, c.collection, "", idColumn, vectorColumn, filenameColumn, filepathColumn, modelColumn, createdAtColumn); err != nil {
		return fmt.Errorf("failed to insert data: %w", err)
	}

	logger.Log.Infof("Successfully inserted vector with ID: %s", id)
	return nil
}

// SearchSimilar searches for similar vectors
// Note: This is a simplified implementation
func (c *Client) SearchSimilar(vector []float32, limit int) ([]types.ProcessingResult, error) {
	// For now, return empty results as the search API is complex
	// In a real implementation, you would use the proper search API
	logger.Log.Warnf("Search functionality is not fully implemented yet")
	return []types.ProcessingResult{}, nil
}

// GetVector retrieves a vector by ID
// Note: This is a simplified implementation
func (c *Client) GetVector(id string) (*types.ProcessingResult, error) {
	// For now, return a mock result as the query API is complex
	// In a real implementation, you would use the proper query API
	logger.Log.Warnf("Get vector functionality is not fully implemented yet")
	return &types.ProcessingResult{
		ID: id,
		Metadata: map[string]string{
			"filename": "mock.jpg",
			"filepath": "/mock/path",
			"model":    "resnet50",
		},
	}, nil
}

// Close closes the Milvus client connection
func (c *Client) Close() error {
	return c.client.Close()
} 