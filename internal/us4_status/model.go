package us4_status

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StatusChange struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	VendorID  primitive.ObjectID `json:"vendor_id" bson:"vendor_id"`
	OldStatus string             `json:"old_status" bson:"old_status"`
	NewStatus string             `json:"new_status" bson:"new_status"`
	Reason    string             `json:"reason" bson:"reason"`
	UserID    string             `json:"user_id" bson:"user_id"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
}
