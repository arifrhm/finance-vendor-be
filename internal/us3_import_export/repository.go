package us3_import_export

import "go.mongodb.org/mongo-driver/mongo"

type Repository struct {
	client *mongo.Client
}

func NewRepository(client *mongo.Client, dbName string) *Repository {
	return &Repository{client: client}
}
