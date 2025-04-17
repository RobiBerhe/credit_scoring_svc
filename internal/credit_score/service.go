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
	CalculateCreditLimit(req *CalculateCreditLimitRequest) (*CalculateCreditLimitResponse, *exception.Exception)
}

type ServiceImpl struct {
	repo    CreditScoreRepository
	accRepo account.AccountRepository
	iqRepo  iqrepo.InQuiryRepo
	// cusRepo customer.CustomerRepository
}

// CalculateCreditLimit implements Service.
func (s *ServiceImpl) CalculateCreditLimit(req *CalculateCreditLimitRequest) (*CalculateCreditLimitResponse, *exception.Exception) {
	// cs, err := s.repo.GetWithCustomerId(req.CustomerId)
	cs, err := s.GetCreditScore(req.CustomerId)
	if err != nil {
		return nil, err
	}
	// log.Println("total credit score: ", cs.Value)
	log.Println("total credit score: ", cs.CreditScore)
	// given the credit score, the minimum avialable credit limit and max credit limit calculate how much credit limit (money) (with linear interpolation) can be given to the customer
	// min credit limit
	//minCL + ((score - min) / (max - min)) * (maxCL - minCL)
	log.Println("min credit limit: ", req.MinCreditLimit)
	//max credit limit
	log.Println("max credit limit: ", req.MaxCreditLimit)
	//credit score
	// log.Println("credit score: ", cs.Value)
	log.Println("credit score: ", cs.CreditScore)
	// value := float32(cs.Value)
	value := float32(cs.CreditScore)
	minCL := float32(req.MinCreditLimit)
	maxCL := float32(req.MaxCreditLimit)
	avialableCreditLimit := minCL + ((value-300)/(850-300))*(maxCL-minCL)
	// avialableCreditLimit :=( req.MinCreditLimit) + ((cs.Value-req.MinCreditLimit)/(req.MaxCreditLimit-req.MinCreditLimit))*(req.MaxCreditLimit-req.MinCreditLimit)
	log.Println("avialable credit limit: ", avialableCreditLimit)

	return &CalculateCreditLimitResponse{AvailableCreditLimit: int(avialableCreditLimit)}, nil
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

	cs, err := s.repo.GetWithCustomerId(customerId)
	if err != nil {
		return nil, err
	}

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
		// paymentsHistoryWeight = (float32(onTimePayments) / float32(totalPayments)) * 35
		paymentsHistoryWeight = (float32(onTimePayments) / float32(totalPayments)) * 30
	}
	log.Printf("payments percentage: %v", paymentsHistoryWeight)
	creditUtilizationWeight := float32(0.0)
	if currentBalance > 0 && totalCreditLimit > 0 {
		// creditUtilizationWeight = (1 - (currentBalance / totalCreditLimit)) * 30
		creditUtilizationWeight = (1 - (currentBalance / totalCreditLimit)) * 25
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
	var avgAgeAccounts int
	if len(allaccs) > 0 {
		avgAgeAccounts = accAges / len(allaccs)
	} else {
		avgAgeAccounts = 0
	}
	// avgAgeAccounts := accAges / len(allaccs)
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
	log.Printf("first score: %v", score)

	reqFactors := (AddRequiredFactors(cs) / 10) * 10

	score = score + float32(reqFactors)

	log.Printf("score: %v", score)
	finalScore := 300 + (score/100)*550
	log.Printf("final score %v", finalScore)
	_, err = s.repo.UpdateValue(cs.CustomerId, int(finalScore))
	if err != nil {
		return nil, err
	}
	return &GetCreditScoreResponse{CreditScore: int(finalScore)}, nil
}

// UpdateCreditScore implements Service.
func (s *ServiceImpl) UpdateCreditScore(customerId uuid.UUID, creditScore *Entity) (*Entity, *exception.Exception) {
	panic("unimplemented")
}

func AddRequiredFactors(cs *Entity) int {
	score := 0
	if cs.HasAccount {
		score = score + 2
	}
	if cs.HasOwnSimCard {
		score = score + 2
	}
	if cs.AgeAbove18 {
		score = score + 2
	}
	if cs.HasRenewedId {
		score = score + 2
	}
	if cs.IsLoanCustomer {
		score = score + 2
	}
	return score
}

func NewService(repo CreditScoreRepository, accRepo account.AccountRepository, inqRepo iqrepo.InQuiryRepo) Service {
	return &ServiceImpl{
		repo:    repo,
		accRepo: accRepo,
		iqRepo:  inqRepo,
		// cusRepo: cusRepo,
	}
}
