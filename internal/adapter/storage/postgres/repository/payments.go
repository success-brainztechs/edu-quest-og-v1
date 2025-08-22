package repository

import (
	"context"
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
