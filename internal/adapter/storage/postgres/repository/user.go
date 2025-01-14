package repository

import (
	"context"
	"database/sql"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"main.go/internal/adapter/storage/postgres"
	"main.go/internal/core/domain"
)

type UserRepository struct {
	DB *postgres.DB
}

func NewUserRepository(db *postgres.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (ur *UserRepository) CreateUser(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error) {
	query, args, err := sq.
		Insert("\"users\"").
		Columns("id", "username", "password", "role_id", "created_at", "updated_at").
		Values(user.User.ID, user.User.UserName, user.User.Password, user.User.RoleId, user.User.CreatedAt, user.User.UpdatedAt).
		Suffix("RETURNING id, username, password, role_id, created_at, updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	err = ur.DB.QueryRow(ctx, query, args...).Scan(
		&user.User.ID,
		&user.User.UserName,
		&user.User.Password,
		&user.User.RoleId,
		&user.User.CreatedAt,
		&user.User.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	return user, nil

}
func (ur *UserRepository) CreateProfile(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error) {

	query, args, err := sq.
		Insert("profile").
		Columns("id", "firstname", "middlename", "lastname", "email", "user_id", "created_at", "updated_at").
		Values(user.Profile.ID, user.Profile.FirstName, user.Profile.MiddleName, user.Profile.LastName, user.Profile.Email, user.User.ID, user.Profile.CreatedAt, user.Profile.UpdatedAt).
		Suffix("RETURNING id, firstname, middlename, lastname, email, user_id, created_at, updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	err = ur.DB.QueryRow(ctx, query, args...).Scan(
		&user.Profile.ID,
		&user.Profile.FirstName,
		&user.Profile.MiddleName,
		&user.Profile.LastName,
		&user.Profile.Email,
		&user.Profile.User_ID,
		&user.Profile.CreatedAt,
		&user.Profile.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	return user, nil

}

func (r *UserRepository) GetUserByUserName(ctx context.Context, email string) (*domain.User, error) {
	query, args, err := sq.
		Select("id", "username", "password", "role_id").
		From("users").
		Where(sq.Eq{"username": email}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var user domain.User

	err = r.DB.QueryRow(ctx, query, args...).Scan(&user.ID,
		&user.UserName,
		&user.Password,
		&user.RoleId,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.Profile, error) {
	var phonenumber sql.NullString
	query, args, err := sq.Select("firstname", "lastname", "phonenumber", "email").
		From("profile").
		Where(sq.Eq{"user_id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var profile domain.Profile

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&profile.FirstName,
		&profile.LastName,
		&phonenumber,
		&profile.Email,
	)

	if err != nil {

		return nil, err
	}

	if phonenumber.Valid {
		profile.PhoneNumber = phonenumber.String
	}

	return &profile, nil
}

func (r *UserRepository) GetRoleIDByRoleType(ctx context.Context, roleType string) (uuid.UUID, error) {
	query, args, err := sq.
		Select("id").
		From("role").
		Where(sq.Eq{"role_type": roleType}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return uuid.Nil, err
	}

	var roleID uuid.UUID
	err = r.DB.QueryRow(ctx, query, args...).Scan(&roleID)
	return roleID, err
}
