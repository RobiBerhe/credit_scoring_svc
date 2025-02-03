package creditscore

import (
	"credit_svc/adapters/repositories/postgres/iqrepo"
	"credit_svc/internal/account"
	"credit_svc/pkg/exception"
	"log"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	GetCreditScore(customerId uuid.UUID) (*GetCreditScoreResponse, *exception.Exception)
	CreateCreditScore(req *CreateCreditScoreRequest) (*Entity, *exception.Exception)
	UpdateCreditScore(customerId uuid.UUID, creditScore *Entity) (*Entity, *exception.Exception)
}

type ServiceImpl struct {
	repo    CreditScoreRepository
	accRepo account.AccountRepository
	iqRepo  iqrepo.InQuiryRepo
	// cusRepo customer.CustomerRepository
}

// CreateCreditScore implements Service.
func (s *ServiceImpl) CreateCreditScore(req *CreateCreditScoreRequest) (*Entity, *exception.Exception) {
	if req.Validate() != nil {
		return nil, req.Validate()
	}
	res, err := s.repo.Create(req.ToEntity())
	if err != nil {
		return nil, err
	}
	return res, nil
}

// GetCreditScore implements Service.
func (s *ServiceImpl) GetCreditScore(customerId uuid.UUID) (*GetCreditScoreResponse, *exception.Exception) {
	// res, err := s.repo.GetByCustomerId(customerId)
	// if err != nil {
	// 	return nil, err
	// }
	// return res, nil
	// get active accounts
	acc, err := s.accRepo.GetAccountsByStatus(customerId, "ACTIVE")
	if err != nil {
		return nil, err
	}
	onTimePayments := 0
	totalPayments := 0
	totalCreditLimit := float32(0.0)
	currentBalance := float32(0.0)
	paymentsHistoryWeight := float32(0.0)
	for _, acc := range acc {
		log.Printf("account name: %v", acc.Name)
		a, e := s.accRepo.GetPaymentHistories(acc.AccountId)
		if e != nil {
			return nil, e
		}
		totalCreditLimit += float32(acc.TotalCreditLimit)
		currentBalance += float32(acc.CurrentBalance)
		for _, p := range a.PaymentHistories {
			log.Printf("payment history: %v", p.Status)
			if p.Status == "ON_TIME" {
				onTimePayments++
			}
		}
		totalPayments += len(a.PaymentHistories)
	}
	log.Printf("on time payments: %v", onTimePayments)
	log.Printf("total payments: %v", totalPayments)
	log.Printf("total credit limit: %v", totalCreditLimit)
	log.Printf("current balance: %v", currentBalance)
	if onTimePayments > 0 && totalPayments > 0 {
		paymentsHistoryWeight = (float32(onTimePayments) / float32(totalPayments)) * 35
	}
	log.Printf("payments percentage: %v", paymentsHistoryWeight)
	creditUtilizationWeight := float32(0.0)
	if currentBalance > 0 && totalCreditLimit > 0 {
		creditUtilizationWeight = (1 - (currentBalance / totalCreditLimit)) * 30
	} else {
		creditUtilizationWeight = 0
	}
	log.Printf("credit utilization weight: %v", creditUtilizationWeight)

	// creditHistoryWeight := 0
	allaccs, err := s.accRepo.GetAllAccounts(customerId)
	if err != nil {
		return nil, err
	}
	accAges := 0
	for _, acc := range allaccs {
		log.Println("account year->>>>>>: ", (time.Now().Year() - acc.CreatedAt.Year()))
		accAges = accAges + (time.Now().Year() - acc.CreatedAt.Year())
	}
	avgAgeAccounts := accAges / len(allaccs)
	log.Printf("avg age accounts %v", avgAgeAccounts)
	normalizedAge := float32(avgAgeAccounts) / 5 //assuming age norimalization factor is 5
	log.Printf("normalized age: %v", normalizedAge)
	lengthOfCreditHistoryWeight := normalizedAge * 15
	log.Printf("length of credit history weight: %v", lengthOfCreditHistoryWeight)

	distinctAccounts, err := s.accRepo.GetDistinctAccounts(customerId)
	if err != nil {
		return nil, err
	}
	log.Printf("distinct accounts: %v", len(distinctAccounts))
	da := len(distinctAccounts)
	diversifyFactor := float32(da) / 5 //assuming diversification factor is 5 (5 types of accounts)
	log.Printf("diversify factor: %v", diversifyFactor)
	creditMixWeight := (diversifyFactor * 10)
	log.Printf("credit mix weight: %v", creditMixWeight)

	inqCount, err := s.iqRepo.GetInquiriesCount(customerId)
	if err != nil {
		return nil, err
	}
	log.Printf("inq count: %v", inqCount)
	penalityFactor := float32(inqCount) / 5 //assuming penalty factor is 5
	log.Printf("penality factor: %v", penalityFactor)
	inquiryWeight := penalityFactor * 10
	log.Printf("inquiry weight: %v", inquiryWeight)

	score := paymentsHistoryWeight + creditUtilizationWeight + lengthOfCreditHistoryWeight + creditMixWeight + inquiryWeight
	log.Printf("score: %v", score)
	finalScore := 300 + (score/100)*550
	log.Printf("final score %v", finalScore)

	return &GetCreditScoreResponse{CreditScore: int(finalScore)}, nil
}

// UpdateCreditScore implements Service.
func (s *ServiceImpl) UpdateCreditScore(customerId uuid.UUID, creditScore *Entity) (*Entity, *exception.Exception) {
	panic("unimplemented")
}

func NewService(repo CreditScoreRepository, accRepo account.AccountRepository, inqRepo iqrepo.InQuiryRepo) Service {
	return &ServiceImpl{
		repo:    repo,
		accRepo: accRepo,
		iqRepo:  inqRepo,
		// cusRepo: cusRepo,
	}
}
