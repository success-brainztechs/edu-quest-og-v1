package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type PaymentRepository interface {
	CreatePaymentRecord(ctx context.Context, payment *domain.Payment) (uuid.UUID, error)
	GetTotalRevenue(ctx context.Context, userID uuid.UUID) (float64, error)
	CreateBankRecord(ctx context.Context, bankDetails *domain.BankRecord) (uuid.UUID, error)
	CreateWithdrawalRequest(ctx context.Context, w *domain.WithdrawalRequest) error
	AddAvailableRevenue(ctx context.Context, data *domain.UpdateRevenueAmount) error
	HasActiveWithdrawalRequest(ctx context.Context, instructorProfileID uuid.UUID) (bool, error)
	GetWithdrawalRequestsForAdmin(ctx context.Context) ([]*domain.WithdrawalRequestDetails, error)
	AddToTotalRevenue(ctx context.Context, data *domain.UpdateRevenueAmount) error
	MarkWithdrawalAsCompleted(ctx context.Context, req *domain.UpdatewithdrawalRequest) error
	SubtractAvailableRevenue(ctx context.Context, data *domain.UpdateRevenueAmount) error
	GetWithdrawalRequestsForAdminFromID(ctx context.Context, withdrawalID uuid.UUID) (*domain.WithdrawalRequestDetails, error)
	GetWithdrawalRequestsForInstructorFromID(ctx context.Context, withdrawalID uuid.UUID) (*domain.WithdrawalRequestDetails, error)
	GetWithdrawalRequestsForInstructor(ctx context.Context, profileID uuid.UUID) ([]*domain.WithdrawalRequestDetails, error)
	CancelWithdrawal(ctx context.Context, req *domain.CancelwithdrawalRequest) error
	GetWithdrawalRequestStatus(ctx context.Context, ID uuid.UUID) (*domain.WithdrawalRequestStatus, error)
	MarkWithdrawalAsProcessing(ctx context.Context, req *domain.ApproveWithdrawalRequest) error
	GetAllConstants(ctx context.Context) ([]*domain.SiteParams, error)
	UpdateConstant(ctx context.Context, key, value string) error
	CreateConstant(ctx context.Context, key, value string) (*domain.SiteParams, error)
	HasBankAccount(ctx context.Context, id uuid.UUID) (bool, error)
	GetInstructorRevenue(ctx context.Context, instructorID uuid.UUID) (*domain.InstructorRevenue, error)
	CountActiveInstructors(ctx context.Context) (int64, error)
	GetDashboardRevenue(ctx context.Context) (*domain.SystemRevenue, error)
	GetBankAccountByInstructor(ctx context.Context, instructorProfileID uuid.UUID) (*domain.BankRecord, error)
	UpdateBankAccount(ctx context.Context, account *domain.BankRecord) error
	CreateCheckoutSession(ctx context.Context, checkoutSession *domain.CheckoutSession) (*domain.CheckoutSession, error)
	CheckIfCheckoutSessionExists(ctx context.Context, sessionId uuid.UUID, userId uuid.UUID, productId uuid.UUID) bool
	InitiatePayment(ctx context.Context, payment *domain.Payment) (*domain.Payment, error)
	GetCoursePrice(ctx context.Context, courseID uuid.UUID) (*float64, error)
}

type PaymentService interface {
	CreatePaymentRecord(ctx context.Context, payment *domain.Payment) (uuid.UUID, error)
	GetTotalRevenue(ctx context.Context, userID uuid.UUID) (float64, error)
	CreateBankRecord(ctx context.Context, bank *domain.BankRecord) (uuid.UUID, error)
	CalculateWithdrawal(ctx context.Context, instructorID uuid.UUID, amount float64) (*domain.WithdrawalCalculation, error)
	RequestWithdrawal(ctx context.Context, input *domain.RequestWithdrawalInput) error
	AddAvailableRevenue(ctx context.Context, data *domain.UpdateRevenueAmount) error
	HasActiveWithdrawalRequest(ctx context.Context, instructorProfileID uuid.UUID) (bool, error)
	GetWithdrawalRequestsForAdmin(ctx context.Context) ([]*domain.WithdrawalRequestDetails, error)
	MarkWithdrawalAsCompleted(ctx context.Context, req *domain.UpdatewithdrawalRequest) error
	SubtractAvailableRevenue(ctx context.Context, data *domain.UpdateRevenueAmount) error
	AddToTotalRevenue(ctx context.Context, data *domain.UpdateRevenueAmount) error
	GetWithdrawalRequestsForAdminFromID(ctx context.Context, withdrawalID uuid.UUID) (*domain.WithdrawalRequestDetails, error)
	GetWithdrawalRequestsForInstructorFromID(ctx context.Context, withdrawalID uuid.UUID) (*domain.WithdrawalRequestDetails, error)
	GetWithdrawalRequestsForInstructor(ctx context.Context, profileID uuid.UUID) ([]*domain.WithdrawalRequestDetails, error)
	CancelWithdrawal(ctx context.Context, req *domain.CancelwithdrawalRequest) error
	MarkWithdrawalAsProcessing(ctx context.Context, req *domain.ApproveWithdrawalRequest) error
	GetConstants(ctx context.Context) ([]*domain.SiteParams, error)
	UpdateConstant(ctx context.Context, req *domain.UpdateConstant) error
	CreateConstant(ctx context.Context, req domain.UpdateConstant) (*domain.SiteParams, error)
	HasBankAccount(ctx context.Context, id uuid.UUID) (bool, error)
	GetInstructorRevenue(ctx context.Context, instructorID uuid.UUID) (*domain.InstructorRevenue, error)
	GetBankAccountByInstructor(ctx context.Context, instructorProfileID uuid.UUID) (*domain.BankRecord, error)
	CreateCheckoutSession(ctx context.Context, checkoutSession *domain.CheckoutSession) (*domain.CheckoutSession, error)
	GetDashboardRevenue(ctx context.Context) (*domain.DashBoardRevenue, error)
	UpdateBankAccount(ctx context.Context, account *domain.BankRecord) error
	InitiatePayment(ctx context.Context, payment *domain.Payment) (*domain.InitiatePaymentAggregate, error)
}
