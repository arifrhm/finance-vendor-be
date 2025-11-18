package us5_comments_logs

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Comment struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	VendorID  primitive.ObjectID `json:"vendor_id" bson:"vendor_id"`
	UserID    string             `json:"user_id" bson:"user_id"`
	Message   string             `json:"message" bson:"message"`
	Mentions  []string           `json:"mentions" bson:"mentions"`
	Replies   []Reply            `json:"replies" bson:"replies"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
}

type Reply struct {
	UserID    string    `json:"user_id" bson:"user_id"`
	Message   string    `json:"message" bson:"message"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}

type LogActivity struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	VendorID  primitive.ObjectID `json:"vendor_id" bson:"vendor_id"`
	Action    string             `json:"action" bson:"action"` // create/update/delete/status
	OldValue  interface{}        `json:"old_value" bson:"old_value"`
	NewValue  interface{}        `json:"new_value" bson:"new_value"`
	Timestamp string             `json:"timestamp" bson:"timestamp"` // dd/mm/yyyy hh:mm — user (GMT+7)
}
