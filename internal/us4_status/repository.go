package us4_status

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Repository struct {
	collection *mongo.Collection
}

func NewRepository(client *mongo.Client, dbName string) *Repository {
	return &Repository{
		collection: client.Database(dbName).Collection("status_changes"),
	}
}

func (r *Repository) ChangeStatus(vendorID primitive.ObjectID, oldStatus, newStatus, reason, userID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	statusChange := StatusChange{
		VendorID:  vendorID,
		OldStatus: oldStatus,
		NewStatus: newStatus,
		Reason:    reason,
		UserID:    userID,
		CreatedAt: time.Now(),
	}

	_, err := r.collection.InsertOne(ctx, statusChange)
	return err
}
