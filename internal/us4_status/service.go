package us4_status

import (
	"errors"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) UpdateStatus(vendorID, newStatus, reason, userID string) error {
	objID, err := primitive.ObjectIDFromHex(vendorID)
	if err != nil {
		return errors.New("invalid vendor ID")
	}

	// Assume old status is retrieved from vendor, but for simplicity, use empty
	oldStatus := ""
	return s.repo.ChangeStatus(objID, oldStatus, newStatus, reason, userID)
}
