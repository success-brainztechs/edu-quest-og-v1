package service

import (
	"context"
	"errors"
	"strconv"

	"github.com/brainztechs/edu-quest/internal/common/utils"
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

	instructorProfileId, err := s.userRepo.GetInstructorProfileIdByUserId(ctx, instructorID)
	if err != nil {
		return nil, err
	}

	availableRevenue, err := s.userRepo.GetInstructorRevenuefromInstructorProfileId(ctx, *instructorProfileId)
	if err != nil {
		return nil, err
	}

	if amount <= 0 {
		return nil, errors.New("amount must be greater than zero")
	}

	if amount > *availableRevenue {
		return nil, errors.New("insufficient balance")
	}
	requiredConstants := make(map[string]string)

	data, err := s.Repo.GetAllConstants(ctx)
	if err != nil {
		return nil, err
	}

	for _, d := range data {
		switch d.ParameterName {
		case "tax_withholding_fee",
			"platform_fee",
			"processing_fee":
			requiredConstants[d.ParameterName] = d.ParameterValue
		}
	}

	platformFeeRate, err := strconv.ParseFloat(requiredConstants["platform_fee"], 64)
	if err != nil {
		return nil, errors.New("invalid platform_fee constant: " + requiredConstants["platform_fee"])
	}
	taxWithholdingRate, err := strconv.ParseFloat(requiredConstants["tax_withholding_fee"], 64)
	if err != nil {
		return nil, errors.New("invalid tax_withholding_fee constant: " + requiredConstants["tax_withholding_fee"])
	}
	processingFeeRate, err := strconv.ParseFloat(requiredConstants["processing_fee"], 64)
	if err != nil {
		return nil, errors.New("invalid processing_fee constant: " + requiredConstants["processing_fee"])
	}

	platformFee := amount * platformFeeRate
	taxWithholding := amount * taxWithholdingRate
	netAmount := amount - (platformFee + taxWithholding + processingFeeRate*100)

	return &domain.WithdrawalCalculation{
		GrossAmount:      amount,
		PlatformFee:      platformFee,
		TaxWithholding:   taxWithholding,
		ProcessingFee:    constants.ProcessingFee,
		NetAmount:        netAmount,
		AvailableBalance: *availableRevenue,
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
	hasRequest, err := s.Repo.HasActiveWithdrawalRequest(ctx, *instructorProfileId)
	if err != nil {
		return err
	}
	if hasRequest {
		return domain.ErrHasPaymentRequest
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
		RefNumber:           utils.GenerateNumericReference(),
	}

	if err := s.Repo.CreateWithdrawalRequest(ctx, withdrawal); err != nil {
		return err
	}
	return nil
}
func (s *PaymentService) AddAvailableRevenue(ctx context.Context, data *domain.UpdateRevenueAmount) error {
	return s.Repo.AddAvailableRevenue(ctx, data)
}
func (s *PaymentService) HasActiveWithdrawalRequest(ctx context.Context, instructorProfileID uuid.UUID) (bool, error) {
	return s.Repo.HasActiveWithdrawalRequest(ctx, instructorProfileID)
}
func (s *PaymentService) GetWithdrawalRequestsForAdmin(ctx context.Context) ([]*domain.WithdrawalRequestDetails, error) {
	return s.Repo.GetWithdrawalRequestsForAdmin(ctx)
}

func (s *PaymentService) SubtractAvailableRevenue(ctx context.Context, data *domain.UpdateRevenueAmount) error {
	return s.Repo.SubtractAvailableRevenue(ctx, data)
}
func (s *PaymentService) MarkWithdrawalAsCompleted(ctx context.Context, req *domain.UpdatewithdrawalRequest) error {
	err := s.Repo.SubtractAvailableRevenue(ctx, &domain.UpdateRevenueAmount{
		InstructorProfileID: req.InstructorProfileId,
		Amount:              req.RequestedAmount})
	if err != nil {
		return err
	}
	return s.Repo.MarkWithdrawalAsCompleted(ctx, req)
}
func (s *PaymentService) AddToTotalRevenue(ctx context.Context, data *domain.UpdateRevenueAmount) error {
	return s.Repo.AddToTotalRevenue(ctx, data)
}
func (s *PaymentService) GetWithdrawalRequestsForAdminFromID(ctx context.Context, withdrawalID uuid.UUID) (*domain.WithdrawalRequestDetails, error) {
	return s.Repo.GetWithdrawalRequestsForAdminFromID(ctx, withdrawalID)

}
func (s *PaymentService) MarkWithdrawalAsProcessing(ctx context.Context, req *domain.ApproveWithdrawalRequest) error {
	return s.Repo.MarkWithdrawalAsProcessing(ctx, req)
}
func (s *PaymentService) GetWithdrawalRequestsForInstructorFromID(ctx context.Context, profileID uuid.UUID) (*domain.WithdrawalRequestDetails, error) {
	return s.Repo.GetWithdrawalRequestsForInstructorFromID(ctx, profileID)
}
func (s *PaymentService) GetWithdrawalRequestsForInstructor(ctx context.Context, profileID uuid.UUID) ([]*domain.WithdrawalRequestDetails, error) {
	id, err := s.userRepo.GetInstructorProfileIdByUserId(ctx, profileID)
	if err != nil {
		return nil, err
	}

	return s.Repo.GetWithdrawalRequestsForInstructor(ctx, *id)
}
func (s *PaymentService) CancelWithdrawal(ctx context.Context, req *domain.CancelwithdrawalRequest) error {

	request, err := s.Repo.GetWithdrawalRequestStatus(ctx, req.WithdrawalID)
	if err != nil {
		return err
	}
	if request.WithdrawalStatus == "pending" {
		return s.Repo.CancelWithdrawal(ctx, req)

	}
	return domain.ErrCannotCancelWithdrawRequest

}
func (s *PaymentService) GetConstants(ctx context.Context) ([]*domain.SiteParams, error) {
	return s.Repo.GetAllConstants(ctx)
}

func (s *PaymentService) UpdateConstant(ctx context.Context, req *domain.UpdateConstant) error {
	return s.Repo.UpdateConstant(ctx, req.Key, req.Value)
}

func (s *PaymentService) CreateConstant(ctx context.Context, req domain.UpdateConstant) (*domain.SiteParams, error) {
	return s.Repo.CreateConstant(ctx, req.Key, req.Value)
}
func (s *PaymentService) HasBankAccount(ctx context.Context, id uuid.UUID) (bool, error) {
	instructorProfileId, err := s.userRepo.GetInstructorProfileIdByUserId(ctx, id)
	if err != nil {
		return false, err
	}
	val, err := s.Repo.HasBankAccount(ctx, *instructorProfileId)
	if err != nil {
		return false, err
	}

	if !val {
		return false, domain.ErrBankDoesNotExist

	}

	return true, nil
}
func (s *PaymentService) GetInstructorRevenue(ctx context.Context, instructorID uuid.UUID) (*domain.InstructorRevenue, error) {

	instructorProfileId, err := s.userRepo.GetInstructorProfileIdByUserId(ctx, instructorID)
	if err != nil {
		return nil, err
	}
	return s.Repo.GetInstructorRevenue(ctx, *instructorProfileId)

}
func (s *PaymentService) GetDashboardRevenue(ctx context.Context) (*domain.DashBoardRevenue, error) {
	activeInstructor, err := s.Repo.CountActiveInstructors(ctx)
	if err != nil {
		return nil, err
	}
	dashbordRevenue, err := s.Repo.GetDashboardRevenue(ctx)
	if err != nil {
		return nil, err
	}
	return &domain.DashBoardRevenue{
			ActiveInstructor:        activeInstructor,
			TotalPlatformCommission: dashbordRevenue.TotalPlatformCommission,
			TotalRevenue:            dashbordRevenue.TotalRevenue},
		nil

}
func (s *PaymentService) GetBankAccountByInstructor(ctx context.Context, instructorProfileID uuid.UUID) (*domain.BankRecord, error) {
	instructorProfileId, err := s.userRepo.GetInstructorProfileIdByUserId(ctx, instructorProfileID)
	if err != nil {
		return nil, err
	}

	return s.Repo.GetBankAccountByInstructor(ctx, *instructorProfileId)
}
