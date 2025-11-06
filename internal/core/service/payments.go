package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/brainztechs/edu-quest/internal/core/constants"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type PaymentService struct {
	Repo     port.PaymentRepository
	userRepo port.UserRepository
}

func NewPaymentService(repo port.PaymentRepository, ur port.UserRepository) *PaymentService {
	return &PaymentService{
		Repo:     repo,
		userRepo: ur,
	}
}

func (s *PaymentService) CreatePaymentRecord(ctx context.Context, payment *domain.Payment) (uuid.UUID, error) {
	return s.Repo.CreatePaymentRecord(ctx, payment)
}
func (s *PaymentService) GetTotalRevenue(ctx context.Context, userID uuid.UUID) (float64, error) {
	return s.Repo.GetTotalRevenue(ctx, userID)
}
func (s *PaymentService) CreateBankRecord(ctx context.Context, bankDetails *domain.BankRecord) (uuid.UUID, error) {

	instructorProfileId, err := s.userRepo.GetInstructorProfileIdByUserId(ctx, bankDetails.InstructorProfileId)
	if err != nil {
		return uuid.Nil, err
	}
	bankDetails.InstructorProfileId = *instructorProfileId
	return s.Repo.CreateBankRecord(ctx, bankDetails)
}

func (s *PaymentService) CalculateWithdrawal(ctx context.Context, instructorID uuid.UUID, amount float64) (*domain.WithdrawalCalculation, error) {

	availableRevenue, err := s.GetTotalRevenue(ctx, instructorID)
	if err != nil {
		return nil, err
	}
	fmt.Println("this is revenue", availableRevenue)
	instructorProfileId, err := s.userRepo.GetInstructorProfileIdByUserId(ctx, instructorID)
	if err != nil {
		return nil, err
	}
	if amount <= 0 {
		return nil, errors.New("amount must be greater than zero")
	}
	fmt.Println("this is instructorProfileid", instructorProfileId)

	if amount > availableRevenue {
		return nil, errors.New("insufficient balance")
	}

	platformFee := amount * constants.PlatformFeeRate
	taxWithholding := amount * constants.TaxWithholdingRate
	netAmount := amount - (platformFee + taxWithholding + constants.ProcessingFee)

	return &domain.WithdrawalCalculation{
		GrossAmount:      amount,
		PlatformFee:      platformFee,
		TaxWithholding:   taxWithholding,
		ProcessingFee:    constants.ProcessingFee,
		NetAmount:        netAmount,
		AvailableBalance: availableRevenue,
	}, nil
}
func (s *PaymentService) RequestWithdrawal(ctx context.Context, input *domain.RequestWithdrawalInput) error {

	calc, err := s.CalculateWithdrawal(ctx, input.InstructorProfileID, input.Amount)
	if err != nil {
		return err
	}
	instructorProfileId, err := s.userRepo.GetInstructorProfileIdByUserId(ctx, input.InstructorProfileID)
	if err != nil {
		return err
	}

	withdrawal := &domain.WithdrawalRequest{
		InstructorProfileID: *instructorProfileId,
		GrossAmount:         calc.GrossAmount,
		PlatformFee:         calc.PlatformFee,
		TaxWithholding:      calc.TaxWithholding,
		ProcessingFee:       calc.ProcessingFee,
		NetAmount:           calc.NetAmount,
		PaymentMethod:       input.PaymentMethod,
		Notes:               input.Notes,
		Status:              "pending",
	}

	if err := s.Repo.CreateWithdrawalRequest(ctx, withdrawal); err != nil {
		return err
	}
	return nil
}
