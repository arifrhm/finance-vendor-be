package us2_listview

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repository struct {
	collection *mongo.Collection
}

func NewRepository(client *mongo.Client, dbName string) *Repository {
	return &Repository{
		collection: client.Database(dbName).Collection("vendors"),
	}
}

func (r *Repository) GetVendorsList(req ListViewRequest) (*ListViewResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Build filter
	filter := bson.M{}
	if req.Filters != nil {
		for key, value := range req.Filters {
			if value != "" {
				filter[key] = bson.M{"$regex": value, "$options": "i"}
			}
		}
	}

	// Count total
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, err
	}

	// Build options
	findOptions := options.Find()
	findOptions.SetSkip(int64((req.Page - 1) * req.Limit))
	findOptions.SetLimit(int64(req.Limit))

	if req.SortBy != "" {
		sortOrder := 1
		if req.SortOrder == "desc" {
			sortOrder = -1
		}
		findOptions.SetSort(bson.M{req.SortBy: sortOrder})
	}

	// Find
	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var vendors []Vendor
	if err = cursor.All(ctx, &vendors); err != nil {
		return nil, err
	}

	totalPages := int((total + int64(req.Limit) - 1) / int64(req.Limit))

	return &ListViewResponse{
		Data:       vendors,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}
