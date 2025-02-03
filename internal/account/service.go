package account

import (
	paymenthistory "credit_svc/internal/payment_history"
	"credit_svc/pkg/exception"

	"github.com/google/uuid"
)

type Service interface {
	CreateCustomerAccount(req *CreateAccountRequest) (*CreateAccountResponse, *exception.Exception)
	MakePaymentHistory(req *paymenthistory.MakePaymentHistoryRequest) (*MakePaymentHistoryResponse, *exception.Exception)
	GetPaymentHistories(accountId uuid.UUID) (*GetPaymentHistoriesResponse, *exception.Exception)
	UpdateAccount(req *UpdateAccountRequest) (*UpdateAccountResponse, *exception.Exception)
}

type ServiceImpl struct {
	AccountRepository
}

// UpdateAccount implements Service.
// Subtle: this method shadows the method (AccountRepository).UpdateAccount of ServiceImpl.AccountRepository.
func (s *ServiceImpl) UpdateAccount(req *UpdateAccountRequest) (*UpdateAccountResponse, *exception.Exception) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	_, err := s.AccountRepository.GetAccount(req.Account.AccountId)
	if err != nil {
		return nil, err
	}
	acc, err := s.AccountRepository.UpdateAccount(&req.Account)
	if err != nil {
		return nil, err
	}
	return &UpdateAccountResponse{Account: acc}, nil
}

// GetPaymentHistories implements Service.
// Subtle: this method shadows the method (AccountRepository).GetPaymentHistories of ServiceImpl.AccountRepository.
func (s *ServiceImpl) GetPaymentHistories(accountId uuid.UUID) (*GetPaymentHistoriesResponse, *exception.Exception) {
	acc, err := s.AccountRepository.GetPaymentHistories(accountId)
	if err != nil {
		return nil, err
	}
	return &GetPaymentHistoriesResponse{AccountId: acc.AccountId.String(), PaymentHistories: acc.PaymentHistories}, nil
}

// MakePaymentHistory implements Service.
func (s *ServiceImpl) MakePaymentHistory(req *paymenthistory.MakePaymentHistoryRequest) (*MakePaymentHistoryResponse, *exception.Exception) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	acc, err := s.AccountRepository.MakePaymentHistory(req)
	if err != nil {
		return nil, err
	}
	return &MakePaymentHistoryResponse{Account: acc}, nil
}

func (s *ServiceImpl) CreateCustomerAccount(req *CreateAccountRequest) (*CreateAccountResponse, *exception.Exception) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	acc, err := s.AccountRepository.CreateAccount(&req.Account)
	if err != nil {
		return nil, err
	}
	acc.CustomerId = req.Account.CustomerId
	return &CreateAccountResponse{Account: acc}, nil
}

func NewService(arepo AccountRepository) Service {
	return &ServiceImpl{AccountRepository: arepo}
}
