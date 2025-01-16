package creditscore

import (
	"credit_svc/pkg/exception"

	"github.com/google/uuid"
)

type Service interface {
	GetCreditScore(customerId uuid.UUID) (*Entity, *exception.Exception)
	CreateCreditScore(req *CreateCreditScoreRequest) (*Entity, *exception.Exception)
	UpdateCreditScore(customerId uuid.UUID, creditScore *Entity) (*Entity, *exception.Exception)
}

type ServiceImpl struct {
	repo CreditScoreRepository
}

// CreateCreditScore implements Service.
func (s *ServiceImpl) CreateCreditScore(req *CreateCreditScoreRequest) (*Entity, *exception.Exception) {
	if req.Validate() != nil {
		return nil, req.Validate()
	}
	res, err := s.repo.Create(req.CreditScore)
	if err != nil {
		return nil, err
	}
	return res, nil
}

// GetCreditScore implements Service.
func (s *ServiceImpl) GetCreditScore(customerId uuid.UUID) (*Entity, *exception.Exception) {
	panic("unimplemented")
}

// UpdateCreditScore implements Service.
func (s *ServiceImpl) UpdateCreditScore(customerId uuid.UUID, creditScore *Entity) (*Entity, *exception.Exception) {
	panic("unimplemented")
}

func NewService(repo CreditScoreRepository) Service {
	return &ServiceImpl{
		repo: repo,
	}
}
