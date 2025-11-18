package us6_rating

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

func (s *Service) AddRating(vendorID, userID string, score int, review string) error {
	objID, err := primitive.ObjectIDFromHex(vendorID)
	if err != nil {
		return errors.New("invalid vendor ID")
	}

	rating := &Rating{
		VendorID:  objID,
		UserID:    userID,
		Score:     score,
		Review:    review,
		CreatedAt: time.Now(),
	}
	return s.repo.AddRating(rating)
}

func (s *Service) GetRatings(vendorID string) ([]Rating, error) {
	objID, err := primitive.ObjectIDFromHex(vendorID)
	if err != nil {
		return nil, errors.New("invalid vendor ID")
	}
	return s.repo.GetRatings(objID)
}
