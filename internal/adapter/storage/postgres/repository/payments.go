package repository

import (
	"context"
	"database/sql"
	"fmt"
	"errors"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type PaymentRepository struct {
	DB *postgres.DB
}

func NewPaymentRepository(db *postgres.DB) *PaymentRepository {
	return &PaymentRepository{DB: db}
}
func (r *PaymentRepository) CreatePaymentRecord(ctx context.Context, payment *domain.Payment) (uuid.UUID, error) {

	query, args, err := sq.Insert("payments").
		Columns(
			"user_id",
			"payment_type",
			"reference_id",
			"reference_type",
			"amount",
			"currency",
			"payment_method",
			"transaction_id",
			"status",
			"paid_at",
			"created_at",
			"updated_at").
		Values(
			payment.UserID,
			payment.PaymentType,
			payment.ReferenceID,
			payment.ReferenceType,
			payment.Amount, payment.Currency,
			payment.PaymentMethod,
			payment.TransactionID,
			payment.Status,
			payment.PaidAt,
			time.Now(),
			time.Now()).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, err
	}

	var insertedID uuid.UUID
	err = r.DB.QueryRow(ctx, query, args...).Scan(&insertedID)
	if err != nil {
		return uuid.Nil, err
	}

	return insertedID, nil
}
func (r *PaymentRepository) GetTotalRevenue(ctx context.Context, userID uuid.UUID) (float64, error) {
	query := sq.
		Select("COALESCE(SUM(P.AMOUNT), 0) AS total_revenue").
		From("PAYMENTS P").
		LeftJoin("COURSES C ON P.REFERENCE_TYPE = 'course' AND P.REFERENCE_ID = C.ID").
		LeftJoin("SESSION_BOOKINGS S ON P.REFERENCE_TYPE = 'session_booking' AND P.REFERENCE_ID = S.ID").
		LeftJoin("USERS U ON (C.CREATED_BY = U.ID OR S.TUTOR_ID = U.ID)").
		Where(sq.Eq{"U.ID": userID}).PlaceholderFormat(sq.Dollar)

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return 0, err
	}

	var totalRevenue float64
	err = r.DB.QueryRow(ctx, sqlStr, args...).Scan(&totalRevenue)
	if err != nil {
		return 0, err
	}

	return totalRevenue, nil
}
func (r *PaymentRepository) CreateBankRecord(ctx context.Context, bankDetails *domain.BankRecord) (uuid.UUID, error) {

	query, args, err := sq.Insert("instructor_bank_accounts").
		Columns("instructor_profile_id", "account_holder_name", "bank_name", "account_number", "account_type").
		Values(bankDetails.InstructorProfileId, bankDetails.AccountHolderName, bankDetails.BankName, bankDetails.AccountNumber, bankDetails.AccountType).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, err
	}

	var insertedID uuid.UUID
	err = r.DB.QueryRow(ctx, query, args...).Scan(&insertedID)
	if err != nil {
		return uuid.Nil, err
	}

	return insertedID, nil
}
func (r *PaymentRepository) GetBankAccountByInstructor(ctx context.Context, instructorProfileID uuid.UUID) (*domain.BankRecord, error) {
	query, args, err := sq.
		Select(
			"ID",
			"INSTRUCTOR_PROFILE_ID",
			"ACCOUNT_HOLDER_NAME",
			"BANK_NAME",
			"ACCOUNT_NUMBER",
			"ACCOUNT_TYPE",
		).
		From("INSTRUCTOR_BANK_ACCOUNTS").
		Where(sq.Eq{"INSTRUCTOR_PROFILE_ID": instructorProfileID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var account domain.BankRecord

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&account.Id,
		&account.InstructorProfileId,
		&account.AccountHolderName,
		&account.BankName,
		&account.AccountNumber,
		&account.AccountType,
	)

	if err != nil {
		return nil, err
	}

	return &account, nil
}

func (r *PaymentRepository) UpdateBankAccount(ctx context.Context, account *domain.BankRecord) error {
	query, args, err := sq.
		Update("instructor_bank_accounts").
		Set("account_holder_name", account.AccountHolderName).
		Set("bank_name", account.BankName).
		Set("account_number", account.AccountNumber).
		Set("account_type", account.AccountType).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": account.Id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build update query: %w", err)
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update bank record: %w", err)
	}

	return nil
}

func (r *PaymentRepository) HasActiveWithdrawalRequest(ctx context.Context, instructorProfileID uuid.UUID) (bool, error) {
	query, args, err := sq.
		Select("1").
		From("WITHDRAWAL_REQUESTS").
		Where(sq.Eq{
			"INSTRUCTOR_PROFILE_ID": instructorProfileID,
		}).
		Where(sq.Expr("STATUS IN ('pending', 'processing')")).
		PlaceholderFormat(sq.Dollar).
		Limit(1).
		ToSql()
	if err != nil {
		return false, err
	}

	var exists int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&exists)
	if err != nil {

		if err.Error() == "no rows in result set" {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (r *PaymentRepository) GetWithdrawalRequestsForAdmin(ctx context.Context) ([]*domain.WithdrawalRequestDetails, error) {

	var nullTime sql.NullTime
	query, args, err := sq.
		Select(
			"W.ID",
			"W.GROSS_AMOUNT",
			"W.PLATFORM_FEE",
			"W.TAX_WITHHOLDING",
			"W.PROCESSING_FEE",
			"W.NET_AMOUNT",
			"W.STATUS",
			"W.REQUESTED_AT",
			"W.SETTLED_AT",
			"W.INSTRUCTOR_PROFILE_ID",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.EMAIL",
		).
		From("WITHDRAWAL_REQUESTS W").
		LeftJoin("INSTRUCTOR_PROFILE IP ON IP.ID = W.INSTRUCTOR_PROFILE_ID").
		LeftJoin("PROFILE P ON P.ID = IP.PROFILE_ID").
		OrderBy("W.REQUESTED_AT DESC").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := r.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var withdrawals []*domain.WithdrawalRequestDetails
	for rows.Next() {
		var w domain.WithdrawalRequestDetails
		err := rows.Scan(
			&w.ID,
			&w.GrossAmount,
			&w.PlatformFee,
			&w.TaxWithholding,
			&w.ProcessingFee,
			&w.NetAmount,
			&w.Status,
			&w.RequestedAt,
			&nullTime,
			&w.InstructorProfileID,
			&w.FirstName,
			&w.LastName,
			&w.Email)

		if err != nil {
			return nil, err
		}
		if nullTime.Valid {
			w.SettledAt = nullTime.Time
		}

		withdrawals = append(withdrawals, &w)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return withdrawals, nil
}
func (r *PaymentRepository) GetWithdrawalRequestsForAdminFromID(ctx context.Context, withdrawalID uuid.UUID) (*domain.WithdrawalRequestDetails, error) {
	var notes sql.NullString
	var nullTime sql.NullTime

	query, args, err := sq.
		Select(
			"W.ID",
			"W.GROSS_AMOUNT",
			"W.PLATFORM_FEE",
			"W.TAX_WITHHOLDING",
			"W.PROCESSING_FEE",
			"W.NET_AMOUNT",
			"W.STATUS",
			"W.REQUESTED_AT",
			"W.INSTRUCTOR_PROFILE_ID",
			"W.NOTES",
			"W.SETTLED_AT",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.EMAIL",
			"B.ACCOUNT_HOLDER_NAME",
			"B.BANK_NAME",
			"B.ACCOUNT_NUMBER",
			"B.ACCOUNT_TYPE",
		).
		From("WITHDRAWAL_REQUESTS W").
		LeftJoin("INSTRUCTOR_PROFILE IP ON IP.ID = W.INSTRUCTOR_PROFILE_ID").
		LeftJoin("PROFILE P ON P.ID = IP.PROFILE_ID").
		LeftJoin("INSTRUCTOR_BANK_ACCOUNTS B ON B.INSTRUCTOR_PROFILE_ID = W.INSTRUCTOR_PROFILE_ID").
		Where(sq.Eq{"W.ID": withdrawalID}).
		OrderBy("W.REQUESTED_AT DESC").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	var w domain.WithdrawalRequestDetails

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&w.ID,
		&w.GrossAmount,
		&w.PlatformFee,
		&w.TaxWithholding,
		&w.ProcessingFee,
		&w.NetAmount,
		&w.Status,
		&w.RequestedAt,
		&w.InstructorProfileID,
		&notes,
		&nullTime,
		&w.FirstName,
		&w.LastName,
		&w.Email,
		&w.AccountHolderName,
		&w.BankName,
		&w.AccountNumber,
		&w.AccountType,
	)
	if notes.Valid {
		w.Notes = notes.String
	}
	if nullTime.Valid {
		w.SettledAt = nullTime.Time
	}

	if err != nil {
		return nil, err
	}

	return &w, nil
}

func (r *PaymentRepository) CreateWithdrawalRequest(ctx context.Context, w *domain.WithdrawalRequest) error {
	query, args, err := sq.
		Insert("withdrawal_requests").
		Columns("instructor_profile_id", "gross_amount", "platform_fee", "tax_withholding", "processing_fee",
			"net_amount", "payment_method", "notes", "status", "ref_num").
		Values(w.InstructorProfileID, w.GrossAmount, w.PlatformFee, w.TaxWithholding, w.ProcessingFee,
			w.NetAmount, w.PaymentMethod, w.Notes, w.Status, w.RefNumber).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	return err
}

func (r *PaymentRepository) MarkWithdrawalAsCompleted(ctx context.Context, req *domain.UpdatewithdrawalRequest) error {
	query, args, err := sq.
		Update("withdrawal_requests").
		Set("status", "completed").
		Set("settled_at", time.Now()).
		Set("processed_by", req.AdminID).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": req.WithdrawalID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}
func (r *PaymentRepository) AddAvailableRevenue(ctx context.Context, data *domain.UpdateRevenueAmount) error {
	sql, args, err := sq.
		Update("instructor_profile").
		Set("instructor_available_revenue", sq.Expr("instructor_available_revenue + ?", data.Amount)).
		Where(sq.Eq{"id": data.InstructorProfileID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, sql, args...)
	return err
}
func (r *PaymentRepository) SubtractAvailableRevenue(ctx context.Context, data *domain.UpdateRevenueAmount) error {
	sql, args, err := sq.
		Update("instructor_profile").
		Set("instructor_available_revenue", sq.Expr("instructor_available_revenue - ?", data.Amount)).
		Where(sq.Eq{"id": data.InstructorProfileID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, sql, args...)
	return err
}
func (r *PaymentRepository) AddToTotalRevenue(ctx context.Context, data *domain.UpdateRevenueAmount) error {
	sql, args, err := sq.
		Update("instructor_profile").
		Set("instructor_total_revenue", sq.Expr("instructor_available_revenue + ?", data.Amount)).
		Where(sq.Eq{"id": data.InstructorProfileID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, sql, args...)
	return err
}
func (r *PaymentRepository) MarkWithdrawalAsProcessing(ctx context.Context, req *domain.ApproveWithdrawalRequest) error {
	query, args, err := sq.
		Update("withdrawal_requests").
		Set("status", "processing").
		Set("processed_at", time.Now()).
		Set("processed_by", req.AdminID).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": req.WithdrawalID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}
func (r *PaymentRepository) GetWithdrawalRequestsForInstructorFromID(ctx context.Context, withdrawalID uuid.UUID) (*domain.WithdrawalRequestDetails, error) {

	var nullTime sql.NullTime

	query, args, err := sq.
		Select(
			"W.ID",
			"W.GROSS_AMOUNT",
			"W.PLATFORM_FEE",
			"W.TAX_WITHHOLDING",
			"W.PROCESSING_FEE",
			"W.NET_AMOUNT",
			"W.STATUS",
			"W.REQUESTED_AT",
			"W.SETTLED_AT",
			"W.INSTRUCTOR_PROFILE_ID",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.EMAIL",
			"W.REF_NUM",
		).
		From("WITHDRAWAL_REQUESTS W").
		LeftJoin("INSTRUCTOR_PROFILE IP ON IP.ID = W.INSTRUCTOR_PROFILE_ID").
		LeftJoin("PROFILE P ON P.ID = IP.PROFILE_ID").
		Where(sq.Eq{"W.ID": withdrawalID}).
		OrderBy("W.REQUESTED_AT DESC").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	var w domain.WithdrawalRequestDetails

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&w.ID,
		&w.GrossAmount,
		&w.PlatformFee,
		&w.TaxWithholding,
		&w.ProcessingFee,
		&w.NetAmount,
		&w.Status,
		&w.RequestedAt,
		&nullTime,
		&w.InstructorProfileID,
		&w.FirstName,
		&w.LastName,
		&w.Email,
		&w.RefNumber,
	)

	if nullTime.Valid {
		w.SettledAt = nullTime.Time
	}
	if err != nil {
		return nil, err
	}

	return &w, nil
}
func (r *PaymentRepository) GetWithdrawalRequestsForInstructor(ctx context.Context, profileID uuid.UUID) ([]*domain.WithdrawalRequestDetails, error) {
	var nullTime sql.NullTime

	query, args, err := sq.
		Select(
			"W.ID",
			"W.GROSS_AMOUNT",
			"W.PLATFORM_FEE",
			"W.TAX_WITHHOLDING",
			"W.PROCESSING_FEE",
			"W.NET_AMOUNT",
			"W.STATUS",
			"W.REQUESTED_AT",
			"W.INSTRUCTOR_PROFILE_ID",
			"W.SETTLED_AT",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.EMAIL",
			"W.REF_NUM",
		).
		From("WITHDRAWAL_REQUESTS W").
		LeftJoin("INSTRUCTOR_PROFILE IP ON IP.ID = W.INSTRUCTOR_PROFILE_ID").
		LeftJoin("PROFILE P ON P.ID = IP.PROFILE_ID").
		Where(sq.Eq{"W.INSTRUCTOR_PROFILE_ID": profileID}).
		OrderBy("W.REQUESTED_AT DESC").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := r.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var withdrawals []*domain.WithdrawalRequestDetails
	for rows.Next() {
		var w domain.WithdrawalRequestDetails
		err := rows.Scan(
			&w.ID,
			&w.GrossAmount,
			&w.PlatformFee,
			&w.TaxWithholding,
			&w.ProcessingFee,
			&w.NetAmount,
			&w.Status,
			&w.RequestedAt,
			&w.InstructorProfileID,
			&nullTime,
			&w.FirstName,
			&w.LastName,
			&w.Email,
			&w.RefNumber,
		)
		if nullTime.Valid {
			w.SettledAt = nullTime.Time
		}
		if err != nil {
			return nil, err
		}
		withdrawals = append(withdrawals, &w)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return withdrawals, nil
}
func (r *PaymentRepository) CancelWithdrawal(ctx context.Context, req *domain.CancelwithdrawalRequest) error {
	query, args, err := sq.
		Update("withdrawal_requests").
		Set("status", "cancelled").
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": req.WithdrawalID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}
func (r *PaymentRepository) GetWithdrawalRequestStatus(ctx context.Context, ID uuid.UUID) (*domain.WithdrawalRequestStatus, error) {
	query, args, err := sq.
		Select(
			"W.ID",
			"W.STATUS",
		).
		From("WITHDRAWAL_REQUESTS W").
		Where(sq.Eq{"W.ID": ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	var w domain.WithdrawalRequestStatus

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&w.WithdrawalID,
		&w.WithdrawalStatus,
	)
	if err != nil {
		return nil, err
	}

	return &w, nil
}
func (r *PaymentRepository) GetAllConstants(ctx context.Context) ([]*domain.SiteParams, error) {
	query, args, err := sq.
		Select("id", "parameter_name", "parameter_value").
		From("site_params").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := r.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var constants []*domain.SiteParams

	for rows.Next() {
		sc := new(domain.SiteParams)
		err := rows.Scan(
			&sc.ID,
			&sc.ParameterName,
			&sc.ParameterValue,
		)
		if err != nil {
			return nil, err
		}
		constants = append(constants, sc)
	}

	return constants, nil
}

func (r *PaymentRepository) UpdateConstant(ctx context.Context, key, value string) error {
	query, args, err := sq.
		Update("site_params").
		Set("parameter_value", value).
		Where(sq.Eq{"parameter_name": key}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	return err
}
func (r *PaymentRepository) CreateConstant(ctx context.Context, key, value string) (*domain.SiteParams, error) {

	query, args, err := sq.
		Insert("site_params").
		Columns("parameter_name", "parameter_value").
		Values(key, value).
		Suffix("RETURNING id, parameter_name, parameter_value").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	var s domain.SiteParams
	err = r.DB.QueryRow(ctx, query, args...).Scan(&s.ID, &s.ParameterName, &s.ParameterValue)
	if err != nil {
		return nil, err
	}
	return &s, nil

}

func (r *PaymentRepository) HasBankAccount(ctx context.Context, id uuid.UUID) (bool, error) {
	query, _, err := sq.
		Select("EXISTS (SELECT 1 FROM instructor_bank_accounts WHERE instructor_profile_id = $1 AND deleted_at IS NULL)").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return false, err
	}

	var exists bool
	err = r.DB.QueryRow(ctx, query, id).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
func (r *PaymentRepository) GetInstructorRevenue(ctx context.Context, instructorID uuid.UUID) (*domain.InstructorRevenue, error) {
	query, _, err := sq.
		Select(
			`SUM(INSTRUCTOR_AVAILABLE_REVENUE) FILTER (WHERE ID = $1) AS instructor_available_revenue`,
			`SUM(INSTRUCTOR_TOTAL_REVENUE) FILTER (WHERE ID = $1) AS total_revenue`,
		).
		From("INSTRUCTOR_PROFILE").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	var stats domain.InstructorRevenue

	err = r.DB.QueryRow(ctx, query, instructorID).Scan(&stats.AvailableRevenue, &stats.TotalRevenue)
	if err != nil {
		return nil, err
	}

	return &stats, nil
}
func (r *PaymentRepository) CountActiveInstructors(ctx context.Context) (int64, error) {
	query, args, err := sq.
		Select("COUNT(id)").
		From("INSTRUCTOR_PROFILE").
		Where(sq.Eq{"deleted_at": nil}).
		Where(sq.Eq{"is_verified": true}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, err
	}

	var count int64
	err = r.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *PaymentRepository) GetDashboardRevenue(ctx context.Context) (*domain.SystemRevenue, error) {
	query, args, err := sq.
		Select(
			`SUM(GROSS_AMOUNT) FILTER (WHERE STATUS = 'completed') AS total_revenue`,
			`SUM(PLATFORM_FEE) FILTER (WHERE STATUS = 'completed') AS total_platform_commission`,
		).
		From("WITHDRAWAL_REQUESTS").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var totalRevenue sql.NullFloat64
	var platformFee sql.NullFloat64

	err = r.DB.QueryRow(ctx, query, args...).Scan(&totalRevenue, &platformFee)
	if err != nil {
		return nil, err
	}
	var systemRevenue domain.SystemRevenue

	if totalRevenue.Valid {
		systemRevenue.TotalRevenue = totalRevenue.Float64
	}
	if platformFee.Valid {
		systemRevenue.TotalPlatformCommission = platformFee.Float64
	}

	return &systemRevenue, nil
}

func (r *PaymentRepository) CreateCheckoutSession(ctx context.Context, checkoutSession *domain.CheckoutSession) (*domain.CheckoutSession, error) {
	query, args, err := sq.Insert("checkout_session").
		Columns(
			"user_id",
			"product_type",
			"product_id").
		Values(
			checkoutSession.UserId,
			checkoutSession.ProductType,
			checkoutSession.ProductId,
		).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(&checkoutSession.Id)
	if err != nil {
		return nil, err
	}

	return checkoutSession, nil
}

func (r *PaymentRepository) CheckIfCheckoutSessionExists(ctx context.Context, sessionId uuid.UUID, userId uuid.UUID, productId uuid.UUID) bool {

	query, _, err := sq.
		Select("EXISTS(SELECT 1 FROM checkout_session WHERE id = ? AND user_id = ? AND product_id = ? AND deleted_at IS NULL)").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return false
	}

	var exists bool
	err = r.DB.QueryRow(ctx, query, sessionId, userId, productId).Scan(&exists)
	if err != nil {
		return false
	}

	return exists

}

func (r *PaymentRepository) InitiatePayment(ctx context.Context, payment *domain.Payment) (*domain.Payment, error) {
	query, args, err := sq.Insert("payments").
		Columns(
			"user_id",
			"payment_type",
			"reference_id",
			"reference_type",
			"amount",
			"currency",
			"payment_method",
			"checkout_session_id",
			"status").
		Values(
			payment.UserID,
			payment.PaymentType,
			payment.ReferenceID,
			payment.ReferenceType,
			payment.Amount,
			payment.Currency,
			payment.PaymentMethod,
			payment.CheckoutSessionId,
			payment.Status,
		).
		Suffix("RETURNING id, user_id, payment_type, reference_id, reference_type, amount, payment_method, status, checkout_session_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&payment.ID,
		&payment.UserID,
		&payment.PaymentType,
		&payment.ReferenceID,
		&payment.ReferenceType,
		&payment.Amount,
		&payment.PaymentMethod,
		&payment.Status,
		&payment.CheckoutSessionId,
	)
	if err != nil {
		return nil, err
	}

	return payment, nil
}

func (r *PaymentRepository) GetCoursePrice(ctx context.Context, courseID uuid.UUID) (*float64, error) {
	var price sql.NullFloat64

	query, args, err := sq.
		Select(`c.price`).
		From("courses AS c").
		Where(sq.Eq{"c.id": courseID}).
		Where("c.deleted_at is NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return nil, errors.New("error creating the query")
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&price,
	)
	if err != nil {
		return nil, err
	}
	return &price.Float64, nil

}
