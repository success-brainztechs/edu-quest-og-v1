package domain

import (
	"time"

	"github.com/google/uuid"
)

type Payment struct {
	ID                uuid.UUID `json:"id"`
	UserID            uuid.UUID `json:"user_id"`
	PaymentType       string    `json:"payment_type"`
	ReferenceID       uuid.UUID `json:"reference_id"`
	ReferenceType     string    `json:"reference_type,omitempty"` // string, not pointer
	Amount            float64   `json:"amount"`
	Currency          string    `json:"currency"`
	PaymentMethod     string    `json:"payment_method,omitempty"`
	TransactionID     string    `json:"transaction_id,omitempty"`
	Status            string    `json:"status"`
	CheckoutSessionId uuid.UUID `json:"checkout_session_id"`
	PaidAt            time.Time `json:"paid_at,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	DeletedAt         time.Time `json:"deleted_at,omitempty"`
}
type BankRecord struct {
	Id                  uuid.UUID `json:"id"`
	InstructorProfileId uuid.UUID `json:"instructor_profile_id"`
	AccountHolderName   string    `json:"account_holder_name"`
	BankName            string    `json:"bank_name"`
	AccountNumber       string    `json:"account_number"`
	AccountType         string    `json:"account_type"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	DeletedAt           time.Time `json:"deleted_at"`
}

type WithdrawalRequest struct {
	ID                  uuid.UUID `json:"id"`
	InstructorProfileID uuid.UUID `json:"instructor_profile_id"`
	GrossAmount         float64   `json:"gross_amount"`
	PlatformFee         float64   `json:"platform_fee"`
	TaxWithholding      float64   `json:"tax_withholding"`
	ProcessingFee       float64   `json:"processing_fee"`
	NetAmount           float64   `json:"net_amount"`
	PaymentMethod       string    `json:"payment_method"`
	Notes               string    `json:"notes"`
	Status              string    `json:"status"`
	RequestedAmount     float64   `json:"requested_amount"`
	RefNumber           string    `json:"ref_number"`
	RequestedAt         time.Time `json:"requested_at"`
	ProcessedAt         time.Time `json:"processed_at"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type WithdrawalCalculation struct {
	GrossAmount      float64 `json:"gross_amount"`
	PlatformFee      float64 `json:"platform_fee"`
	TaxWithholding   float64 `json:"tax_withholding"`
	ProcessingFee    float64 `json:"processing_fee"`
	NetAmount        float64 `json:"net_amount"`
	AvailableBalance float64 `json:"available_balance"`
}

type RequestWithdrawalInput struct {
	InstructorProfileID uuid.UUID `json:"instructor_profile_id"`
	Amount              float64   `json:"amount" binding:"required"`
	PaymentMethod       string    `json:"payment_method" binding:"required"`
	Notes               string    `json:"notes"`
}
type UpdateRevenueAmount struct {
	InstructorProfileID uuid.UUID `json:"instructor_profile_id"`
	Amount              float64   `json:"amount" binding:"required"`
}
type WithdrawalRequestDetails struct {
	ID                  uuid.UUID `json:"id"`
	GrossAmount         float64   `json:"gross_amount"`
	PlatformFee         float64   `json:"platform_fee"`
	TaxWithholding      float64   `json:"tax_withholding"`
	ProcessingFee       float64   `json:"processing_fee"`
	NetAmount           float64   `json:"net_amount"`
	Status              string    `json:"status"`
	RequestedAt         time.Time `json:"requested_at"`
	SettledAt           time.Time `json:"settled_at"`
	InstructorProfileID uuid.UUID `json:"instructor_profile_id"`
	Notes               string    `json:"notes"`
	AccountHolderName   string    `json:"account_holder_name"`
	BankName            string    `json:"bank_name"`
	AccountNumber       string    `json:"account_number"`
	AccountType         string    `json:"account_type"`
	FirstName           string    `json:"first_name"`
	LastName            string    `json:"last_name"`
	Email               string    `json:"email"`
	RefNumber           string    `json:"ref_number"`
}
type UpdatewithdrawalRequest struct {
	RequestedAmount     float64   `json:"requested_amount"`
	AdminID             uuid.UUID `json:"admin_id"`
	WithdrawalID        uuid.UUID `json:"withdrawal_id"`
	InstructorProfileId uuid.UUID `json:"instructor_profile_id"`
}

type ConstantResponse struct {
	PlatformFeeRate    float64 `json:"platform_fee"`
	TaxWithholdingRate float64 `json:"tax_withhodling_fee"`
	ProcessingFee      float64 `json:"processing_fee"`
}
type CancelwithdrawalRequest struct {
	WithdrawalID        uuid.UUID `json:"withdrawal_id"`
	InstructorProfileId uuid.UUID `json:"instructor_profile_id"`
}
type WithdrawalRequestStatus struct {
	WithdrawalID     uuid.UUID `json:"withdrawal_id"`
	WithdrawalStatus string    `json:"withdrawal_status"`
}
type ApproveWithdrawalRequest struct {
	AdminID      uuid.UUID `json:"admin_id"`
	WithdrawalID uuid.UUID `json:"withdrawal_id"`
}
type SiteParams struct {
	ID             uuid.UUID `json:"id"`
	ParameterName  string    `json:"parameter_name"`
	ParameterValue string    `json:"parameter_value"`
}
type UpdateConstant struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type InstructorRevenue struct {
	AvailableRevenue float64 `json:"available_revenue"`
	TotalRevenue     float64 `json:"total_revenue"`
}
type SystemRevenue struct {
	TotalPlatformCommission float64 `json:"available_revenue"`
	TotalRevenue            float64 `json:"total_revenue"`
}
type DashBoardRevenue struct {
	ActiveInstructor        int64   `json:"active_instructor"`
	TotalPlatformCommission float64 `json:"available_revenue"`
	TotalRevenue            float64 `json:"total_revenue"`
}

type CheckoutSession struct {
	Id          uuid.UUID `json:"id"`
	UserId      uuid.UUID `json:"user_id"`
	ProductType string    `json:"product_type"`
	ProductId   uuid.UUID `json:"product_id"`
	PaymentId   uuid.UUID `json:"payment_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   time.Time `json:"deleted_at,omitempty"`
}

type InitiatePaymentAggregate struct {
	Payment
	Esewa EsewaPaymentInitiationRequest `json:"esewa"`
}
