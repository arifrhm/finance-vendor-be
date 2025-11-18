package us5_comments_logs

import (
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateComment(vendorID, userID, message string, mentions []string) error {
	objID, err := primitive.ObjectIDFromHex(vendorID)
	if err != nil {
		return errors.New("invalid vendor ID")
	}

	comment := &Comment{
		VendorID:  objID,
		UserID:    userID,
		Message:   message,
		Mentions:  mentions,
		CreatedAt: time.Now(),
	}
	return s.repo.AddComment(comment)
}

func (s *Service) GetComments(vendorID string) ([]Comment, error) {
	objID, err := primitive.ObjectIDFromHex(vendorID)
	if err != nil {
		return nil, errors.New("invalid vendor ID")
	}
	return s.repo.GetComments(objID)
}

func (s *Service) LogActivity(vendorID, action string, oldValue, newValue interface{}) error {
	objID, err := primitive.ObjectIDFromHex(vendorID)
	if err != nil {
		return errors.New("invalid vendor ID")
	}

	log := &LogActivity{
		VendorID:  objID,
		Action:    action,
		OldValue:  oldValue,
		NewValue:  newValue,
		Timestamp: time.Now().Format("02/01/2006 15:04 — user (GMT+7)"),
	}
	return s.repo.AddLog(log)
}
