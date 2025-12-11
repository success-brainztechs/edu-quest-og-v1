package service

import (
	"context"
	"errors"
	"fmt"
	"os"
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

func (s *PaymentService) UpdateBankAccount(ctx context.Context, account *domain.BankRecord) error {

	if account.AccountHolderName == "" || account.BankName == "" || account.AccountNumber == "" {
		return fmt.Errorf("bank details cannot be empty")
	}

	err := s.Repo.UpdateBankAccount(ctx, account)
	if err != nil {
		return err
	}

	return nil
}

func (s *PaymentService) CreateCheckoutSession(ctx context.Context, checkoutSession *domain.CheckoutSession) (*domain.CheckoutSession, error) {
	return s.Repo.CreateCheckoutSession(ctx, checkoutSession)
}

func (s *PaymentService) InitiatePayment(ctx context.Context, payment *domain.Payment) (*domain.InitiatePaymentAggregate, error) {

	ok, err := s.userRepo.IsEmailVerified(ctx, payment.UserID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrEnrollement
	}

	exists := s.Repo.CheckIfCheckoutSessionExists(ctx, payment.CheckoutSessionId, payment.UserID, payment.ReferenceID)
	if !exists {
		return nil, fmt.Errorf("checkout session doesn't exist")
	}

	//TODO REFACTOR: Use switch case intead for course, session etc.
	if payment.ReferenceType == "course" {
		coursePricePtr, err := s.Repo.GetCoursePrice(ctx, payment.ReferenceID)
		if err != nil {
			return nil, err
		}

		if coursePricePtr != nil {
			payment.Amount = *coursePricePtr
		}
	} else {
		//TODO: Handle if type is not course
		payment.Amount = 0
	}

	payment.Status = "initiated"

	payment, err = s.Repo.InitiatePayment(ctx, payment)
	if err != nil {
		return nil, err
	}

	//The following thing should ideally come from environment
	//TODO REFACTOR: Add switch case for esewa, khalti etc
	productDeliveryCharge := "0"
	productServiceCharge := "0"
	productCode := os.Getenv("ESEWA_PRODUCT_CODE")
	EsewaSecretKey := os.Getenv("ESEWA_SECRET_KEY")
	successUrl := os.Getenv("ESEWA_REDIRECTION_BASE_URL") + "/checkout/success"
	failureUrl := os.Getenv("ESEWA_REDIRECTION_BASE_URL") + "/checkout/failure"

	sig, signedFields := utils.GenerateSignature(strconv.FormatFloat(payment.Amount, 'f', -1, 64), payment.CheckoutSessionId.String(), productCode, EsewaSecretKey)

	paymentAggregate := &domain.InitiatePaymentAggregate{
		Payment: *payment,
		Esewa: domain.EsewaPaymentInitiationRequest{
			Amount:                strconv.FormatFloat(payment.Amount, 'f', -1, 64),
			ProductDeliveryCharge: productDeliveryCharge,
			ProductServiceCharge:  productServiceCharge,
			SuccessURL:            successUrl,
			FailureURL:            failureUrl,
			ProductCode:           productCode,
			Signature:             sig,
			SignedFieldNames:      signedFields,
			TaxAmount:             "0",
			TotalAmount:           strconv.FormatFloat(payment.Amount, 'f', -1, 64),
			TransactionUUID:       payment.CheckoutSessionId.String(),
		},
	}

	return paymentAggregate, nil
}
