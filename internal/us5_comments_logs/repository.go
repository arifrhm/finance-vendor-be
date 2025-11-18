package us5_comments_logs

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Repository struct {
	commentsCollection *mongo.Collection
	logsCollection     *mongo.Collection
}

func NewRepository(client *mongo.Client, dbName string) *Repository {
	return &Repository{
		commentsCollection: client.Database(dbName).Collection("comments"),
		logsCollection:     client.Database(dbName).Collection("logs"),
	}
}

func (r *Repository) AddComment(comment *Comment) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := r.commentsCollection.InsertOne(ctx, comment)
	return err
}

func (r *Repository) GetComments(vendorID primitive.ObjectID) ([]Comment, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := r.commentsCollection.Find(ctx, bson.M{"vendor_id": vendorID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var comments []Comment
	if err = cursor.All(ctx, &comments); err != nil {
		return nil, err
	}
	return comments, nil
}

func (r *Repository) AddLog(log *LogActivity) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := r.logsCollection.InsertOne(ctx, log)
	return err
}
