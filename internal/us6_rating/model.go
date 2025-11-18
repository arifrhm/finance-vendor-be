package us6_rating

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Rating struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	VendorID  primitive.ObjectID `json:"vendor_id" bson:"vendor_id"`
	UserID    string             `json:"user_id" bson:"user_id"`
	Score     int                `json:"score" bson:"score"`
	Review    string             `json:"review" bson:"review"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
}
