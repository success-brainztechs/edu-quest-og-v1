package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
		Select("users.id", "users.username", "users.password", "users.role_id", "role.role_type").
		From("users").
		Join("role ON users.role_id = role.id").
		Where(sq.Eq{"users.username": email}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var user domain.User
	user.Role = &domain.Role{}

	err = r.DB.QueryRow(ctx, query, args...).Scan(&user.ID,
		&user.UserName,
		&user.Password,
		&user.RoleId,
		&user.Role.RoleType,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) GetInstructorNameOfPublishedCourse(ctx context.Context) ([]string, error) {
	query, args, err := sq.
		Select("CONCAT(p.firstname, ' ', p.lastname) AS name").
		From("profile AS p").
		Join("users AS u ON u.id = p.user_id").
		Join("role AS r ON r.id = u.role_id").
		Join("courses AS c ON c.created_by = u.id").
		Where(sq.Eq{"r.role_type": "ROLE_INSTRUCTOR"}).
		Where(sq.Eq{"c.status": "published"}).
		GroupBy("name").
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

	var names []string

	for rows.Next() {
		var name string
		err := rows.Scan(&name)
		if err != nil {
			return nil, err
		}

		// Append the name to the list
		names = append(names, name)
	}

	if len(names) == 0 {
		return nil, fmt.Errorf("no instructors found")
	}

	return names, nil
}

func (r *UserRepository) GetProfileByUserID(ctx context.Context, id uuid.UUID) (*domain.Profile, error) {
	var phonenumber, bio sql.NullString

	query, args, err := sq.Select(
		"id", "firstname", "middlename", "lastname", "phonenumber", "bio",
		"email", "user_id").
		From("profile").
		Where(sq.Eq{"user_id": id}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var profile domain.Profile

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&profile.ID,         // UUID
		&profile.FirstName,  // String
		&profile.MiddleName, // String
		&profile.LastName,   // String
		&phonenumber,        // sql.NullString for nullable field
		&bio,
		&profile.Email,
		&profile.User_ID, // UUID
	)

	if err != nil {
		return nil, err
	}

	// Handle nullable fields
	if phonenumber.Valid {
		profile.PhoneNumber = phonenumber.String
	} else {
		profile.PhoneNumber = ""
	}
	if bio.Valid {
		profile.Bio = bio.String
	} else {
		profile.Bio = ""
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

func (r *UserRepository) GetUserById(ctx context.Context, userId uuid.UUID) (*domain.User, error) {

	var user domain.User
	query, args, err := sq.
		Select("id", "username", "password", "role_id").
		From("users").
		Where(sq.Eq{"id": userId}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, errors.New("cannot find the user")
	}
	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&user.ID,
		&user.UserName,
		&user.Password,
		&user.RoleId,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil

}

func (r *UserRepository) UpdatePassword(ctx context.Context, newPassword string, userID uuid.UUID) error {

	query, args, err := sq.
		Update("users").
		Set("password", newPassword).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": userID}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build SQL query: %w", err)
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	return nil
}

func (r *UserRepository) Update(ctx context.Context, profile *domain.Profile) (*domain.Profile, error) {

	firstName := nullString(profile.FirstName)
	middleName := nullString(profile.MiddleName)
	lastName := nullString(profile.LastName)
	phoneNumber := nullString(profile.PhoneNumber)
	bio := nullString(profile.Bio)

	query, args, err := r.DB.QueryBuilder.Update("profile").
		Set("firstname", sq.Expr("COALESCE(?, firstname)", firstName)).
		Set("middlename", sq.Expr("COALESCE(?, middlename)", middleName)).
		Set("lastname", sq.Expr("COALESCE(?, lastname)", lastName)).
		Set("phonenumber", sq.Expr("COALESCE(?, phonenumber)", phoneNumber)).
		Set("bio", sq.Expr("COALESCE(?, bio)", bio)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": profile.ID}).
		Suffix("RETURNING id, firstname, middlename,lastname, phonenumber,bio, updated_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	// Execute the query
	row := r.DB.QueryRow(ctx, query, args...)
	if err := row.Scan(
		&profile.ID,
		&profile.FirstName,
		&profile.MiddleName,
		&profile.LastName,
		&profile.PhoneNumber,
		&profile.Bio,
		&profile.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("profile not found; update failed")
		}

		if r.DB.ErrorCode(err) == "23505" {
			return nil, errors.New("conflict with existing unique data")
		}

		return nil, fmt.Errorf("database execution error: %w", err)
	}

	return profile, nil
}
