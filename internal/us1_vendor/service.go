package us1_vendor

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

func (s *Service) CreateVendor(vendor *Vendor) error {
	if vendor.SupplierNumber == "" {
		return errors.New("supplier number is required")
	}
	return s.repo.Create(vendor)
}

func (s *Service) GetVendorByID(id string) (*Vendor, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid ID")
	}
	return s.repo.GetByID(objID)
}

func (s *Service) UpdateVendor(id string, vendor *Vendor) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid ID")
	}
	return s.repo.Update(objID, vendor)
}

func (s *Service) DeleteVendor(id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid ID")
	}
	return s.repo.Delete(objID)
}
