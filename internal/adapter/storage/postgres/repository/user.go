package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return nil, domain.ErrConflictingData
		}
	}
	return user, nil

}

func (ur *UserRepository) CreateProfile(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error) {

	query, args, err := sq.
		Insert("profile").
		Columns("id", "firstname", "middlename", "lastname", "phonenumber", "email", "user_id", "created_at", "updated_at").
		Values(user.Profile.ID, user.Profile.FirstName, user.Profile.MiddleName, user.Profile.LastName, user.Profile.PhoneNumber, user.Profile.Email, user.User.ID, user.Profile.CreatedAt, user.Profile.UpdatedAt).
		Suffix("RETURNING id, firstname, middlename, lastname, phonenumber, email, user_id, created_at, updated_at").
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
		&user.Profile.PhoneNumber,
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

func (r *UserRepository) GetProfileByUserID(ctx context.Context, id uuid.UUID) (*domain.Profile, string, error) {
	var phonenumber, bio sql.NullString

	query, args, err := sq.Select(
		"p.id", "p.firstname", "p.middlename", "p.lastname", "p.phonenumber", "p.bio",
		"p.email", "p.user_id", "r.role_type").
		From("profile AS P").
		Join("users U ON U.ID=P.USER_ID").
		Join("ROLE R ON R.ID=U.ROLE_ID").
		Where(sq.Eq{"P.user_id": id}).
		Where("p.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, "", err
	}

	var profile domain.Profile
	var roletype string

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&profile.ID,         // UUID
		&profile.FirstName,  // String
		&profile.MiddleName, // String
		&profile.LastName,   // String
		&phonenumber,        // sql.NullString for nullable field
		&bio,
		&profile.Email,
		&profile.User_ID, // UUID
		&roletype,
	)

	if err != nil {
		return nil, "", err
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

	return &profile, roletype, nil
}

func (r *UserRepository) GetProfileIdByUserId(ctx context.Context, id uuid.UUID) (*uuid.UUID, error) {
	query, args, err := sq.Select(
		"p.id").
		From("profile AS P").
		Where(sq.Eq{"P.user_id": id}).
		Where("p.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var profileId *uuid.UUID

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&profileId,
	)

	if err != nil {
		return nil, err
	}

	return profileId, err
}

func (r *UserRepository) GetInstructorProfileIdByUserId(ctx context.Context, id uuid.UUID) (*uuid.UUID, error) {
	query, args, err := sq.Select(
		"ip.id").
		From("instructor_profile AS ip").
		Join("profile p ON p.id=ip.profile_id").
		Join("users u ON u.id=p.user_id").
		Where(sq.Eq{"u.id": id}).
		Where("p.deleted_at IS NULL").
		Where("ip.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var profileId *uuid.UUID

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&profileId,
	)

	if err != nil {
		return nil, err
	}

	return profileId, err
}

func (r *UserRepository) CompleteBasicProfile(ctx context.Context, instructor *domain.InstructorBioAggregate, profileId *uuid.UUID) (*domain.InstructorBioAggregate, error) {
	query, args, err := sq.
		Update("profile").
		Set("profile_pic", instructor.ProfilePhotoUrl).
		Set("bio", instructor.Bio).
		Set("country", instructor.Country).
		Set("date_of_birth", instructor.DateOfBirth).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": profileId}).
		Where("deleted_at IS NULL").
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&profileId,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scan returning profile id: %w", err)
	}

	return instructor, nil
}

func (r *UserRepository) CreateInstructorProfile(ctx context.Context, instructor *domain.InstructorBioAggregate, profileId *uuid.UUID) (*domain.InstructorBioAggregate, error) {

	audienceLevelsJSON, err := json.Marshal(instructor.AudienceLevels)
	if err != nil {
		return nil, err
	}

	teachingMethodsJSON, err := json.Marshal(instructor.TeachingMethods)
	if err != nil {
		return nil, err
	}

	query, args, err := sq.
		Insert("instructor_profile").
		Columns("profile_id", "years_of_experience", "employment_status", "linkedin_url", "preferred_audience_level", "teaching_method").
		Values(profileId, instructor.YearsOfExperience, instructor.EmploymentStatus, instructor.LinkedUrl, audienceLevelsJSON, teachingMethodsJSON).
		Suffix("RETURNING id, years_of_experience, employment_status, linkedin_url, preferred_audience_level, teaching_method").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var audienceLevelsRaw, teachingMethodsRaw []byte

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&instructor.Id,
		&instructor.YearsOfExperience,
		&instructor.EmploymentStatus,
		&instructor.LinkedUrl,
		&audienceLevelsRaw,
		&teachingMethodsRaw,
	)

	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(audienceLevelsRaw, &instructor.AudienceLevels); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(teachingMethodsRaw, &instructor.TeachingMethods); err != nil {
		return nil, err
	}

	return instructor, nil
}

func (r *UserRepository) CheckIfLanguageExists(ctx context.Context, languageId uuid.UUID) bool {

	query, _, err := sq.
		Select("EXISTS(SELECT 1 FROM language  WHERE id = ? AND deleted_at IS NULL)").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return false
	}

	var exists bool
	err = r.DB.QueryRow(ctx, query, languageId).Scan(&exists)
	if err != nil {
		return false
	}

	if exists {
		return true
	}
	return false
}

func (r *UserRepository) CheckIfCategoryExists(ctx context.Context, catetoryId uuid.UUID) bool {

	query, _, err := sq.
		Select("EXISTS(SELECT 1 FROM course_category  WHERE id = ? AND deleted_at IS NULL)").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return false
	}

	var exists bool
	err = r.DB.QueryRow(ctx, query, catetoryId).Scan(&exists)
	if err != nil {
		return false
	}

	if exists {
		return true
	}
	return false
}

func (r *UserRepository) InsertInstructorLangauge(ctx context.Context, instructorProfileId uuid.UUID, languageId uuid.UUID) error {
	query, args, err := sq.
		Insert("instructor_languages").
		Columns("instructor_profile_id", "language_id").
		Values(instructorProfileId, languageId).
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

func (r *UserRepository) InsertInstructorCourseCategory(ctx context.Context, instructorProfileId uuid.UUID, categoryId uuid.UUID) error {
	query, args, err := sq.
		Insert("instructor_course_categories").
		Columns("instructor_profile_id", "course_category_id").
		Values(instructorProfileId, categoryId).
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

func (r *UserRepository) InsertInstructorCertification(ctx context.Context, certificate *domain.Certificate, profileId uuid.UUID) (*domain.Certificate, error) {

	// In this case the profileId is not the id of profile table but id of instructor_profile table
	query, args, err := sq.
		Insert("certification").
		Columns("subject_name", "certificate_name", "description", "issued_by", "from_year", "to_year", "pdf_url", "instructor_profile_id").
		Values(certificate.Subject, certificate.CertificateName, certificate.Description, certificate.IssuedBy, certificate.FromYear, certificate.ToYear, certificate.CertificateFileUrl, profileId).
		Suffix("RETURNING id, subject_name, certificate_name, description, issued_by, from_year, to_year, pdf_url, instructor_profile_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&certificate.Id,
		&certificate.Subject,
		&certificate.CertificateName,
		&certificate.Description,
		&certificate.IssuedBy,
		&certificate.FromYear,
		&certificate.ToYear,
		&certificate.CertificateFileUrl,
		&profileId,
	)

	if err != nil {
		return nil, err
	}

	return certificate, nil
}

func (r *UserRepository) InsertInstructorEducation(ctx context.Context, education *domain.Education, profileId uuid.UUID) (*domain.Education, error) {

	// In this case the profileId is not the id of profile table but id of instructor_profile table
	query, args, err := sq.
		Insert("education").
		Columns("university", "degree", "specialization", "from_year", "to_year", "pdf_url", "instructor_profile_id").
		Values(education.University, education.Degree, education.Specialization, education.FromYear, education.ToYear, education.DegreeCertificateUrl, profileId).
		Suffix("RETURNING id, university, degree, specialization, from_year, to_year, pdf_url, instructor_profile_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&education.Id,
		&education.University,
		&education.Degree,
		&education.Specialization,
		&education.FromYear,
		&education.ToYear,
		&education.DegreeCertificateUrl,
		&profileId,
	)

	if err != nil {
		return nil, err
	}

	return education, nil
}

func (r *UserRepository) InsertInstructorPricing(ctx context.Context, pricing *domain.Pricing, profileId uuid.UUID) (*domain.Pricing, error) {

	// In this case the profileId is not the id of profile table but id of instructor_profile table
	query, args, err := sq.
		Insert("pricing").
		Columns("hourly_base_rate", "trial_class_rate", "multi_session_discount", "instructor_profile_id").
		Values(pricing.HourlyBaseRate, pricing.TrialClassRate, pricing.MultiSessionDiscount, profileId).
		Suffix("RETURNING id, hourly_base_rate, trial_class_rate, multi_session_discount, instructor_profile_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&pricing.Id,
		&pricing.HourlyBaseRate,
		&pricing.TrialClassRate,
		&pricing.MultiSessionDiscount,
		&profileId,
	)

	if err != nil {
		return nil, err
	}

	return pricing, nil
}

func (r *UserRepository) InsertInstructorVideoUrl(ctx context.Context, video_url string, profileId uuid.UUID) (*string, error) {
	query, args, err := sq.
		Update("instructor_profile").
		Set("introduction_video_url", video_url).
		Where(sq.Eq{"profile_id": profileId}).
		Where("deleted_at IS NULL").
		Suffix("RETURNING introduction_video_url").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&video_url,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scan inserted video url: %w", err)
	}

	return &video_url, nil
}

func (r *UserRepository) InsertInstructorAvailability(ctx context.Context, availability *domain.InstructorAvailability, profileId uuid.UUID) (*domain.InstructorAvailability, error) {
	availabilityJSON, err := json.Marshal(availability.Availability)
	if err != nil {
		return nil, err
	}

	query, args, err := sq.
		Insert("availability").
		Columns("timezone", "availability_data", "instructor_profile_id").
		Values(availability.Timezone, availabilityJSON, profileId).
		Suffix("RETURNING id, timezone, availability_data, instructor_profile_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var AvailabilityRaw []byte

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&availability.Id,
		&availability.Timezone,
		&AvailabilityRaw,
		&profileId,
	)

	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(AvailabilityRaw, &availability.Availability); err != nil {
		return nil, err
	}

	return availability, nil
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
