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
	"github.com/jackc/pgx/v5/pgconn"
)

type UserRepository struct {
	DB *postgres.DB
}

func NewUserRepository(db *postgres.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (ur *UserRepository) CreateOTP(ctx context.Context, otp *domain.OTP) (*domain.OTP, error) {
	query, args, err := sq.
		Insert("otp").
		Columns("token", "customer_profile_id", "expires_at", "used_at", "created_at", "updated_at").
		Values(otp.Token, otp.CustomerProfileID, time.Now().Add(72*time.Hour), nil, time.Now(), time.Now()).
		Suffix("RETURNING id, token, customer_profile_id, expires_at, used_at, created_at, updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	err = ur.DB.QueryRow(ctx, query, args...).Scan(&otp.ID,
		&otp.Token,
		&otp.CustomerProfileID,
		&otp.ExpiresAt,
		&otp.UsedAt,
		&otp.CreatedAt,
		&otp.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("error inserting OTP: %w", err)
	}
	return otp, nil

}
func (ur *UserRepository) GetOtpFromProfileID(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Select("token").
		From("otp").
		Where(sq.Eq{"customer_profile_id": id}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, err
	}
	var token uuid.UUID
	err = ur.DB.QueryRow(ctx, query, args...).Scan(
		&token,
	)

	if err != nil {
		return uuid.Nil, fmt.Errorf("error inserting OTP: %w", err)
	}
	return token, nil

}

func (ur *UserRepository) UseOTP(ctx context.Context, token string) error {
	query := `DELETE FROM otp WHERE token = $1`
	_, err := ur.DB.Exec(ctx, query, token)

	// delete otp

	if err != nil {
		return fmt.Errorf("error updating OTP: %w", err)
	}

	return nil
}

func (ur *UserRepository) GetOTP(ctx context.Context, otpCode string) (*domain.OTP, error) {
	var otp domain.OTP
	var expiresAt sql.NullTime
	var usedAt sql.NullTime
	var createdAt sql.NullTime
	var updatedAt sql.NullTime
	query, args, err := sq.
		Select("id", "token", "customer_profile_id", "expires_at", "used_at", "created_at", "updated_at").
		From("otp").
		Where(sq.Eq{"value": otpCode}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = ur.DB.QueryRow(ctx, query, args...).Scan(
		&otp.ID,
		&otp.Token,
		&otp.CustomerProfileID,
		&createdAt,
		&usedAt,
		&updatedAt,
		&expiresAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Return nil if no rows found
		}
		return nil, fmt.Errorf("error querying OTP: %w", err)
	}

	if expiresAt.Valid {
		otp.ExpiresAt = expiresAt.Time
	} else {
		otp.ExpiresAt = time.Time{}
	}

	if usedAt.Valid {
		otp.UsedAt = &usedAt.Time
	} else {
		otp.UsedAt = nil
	}

	if createdAt.Valid {
		otp.CreatedAt = createdAt.Time
	} else {
		otp.CreatedAt = time.Time{}
	}

	if updatedAt.Valid {
		otp.UpdatedAt = updatedAt.Time
	} else {
		otp.UpdatedAt = time.Time{}
	}

	return &otp, nil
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
			return nil, domain.ErrExisitingEmail
		}
	}
	return user, nil

}

func (ur *UserRepository) CreateProfile(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error) {

	query, args, err := sq.
		Insert("profile").
		Columns("id", "firstname", "middlename", "lastname", "phonenumber", "email", "user_id", "created_at", "updated_at").
		Values(user.Profile.ID, user.Profile.FirstName, user.Profile.MiddleName, user.Profile.LastName, user.Profile.PhoneNumber, user.Profile.Email, user.User.ID, time.Now(), time.Now()).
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
		&user.Profile.UserID,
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

func (r *UserRepository) GetProfileByUserID(ctx context.Context, id *uuid.UUID) (*domain.ProfileWithRole, error) {

	var phonenumber, bio, profilePic, country, address sql.NullString

	query, args, err := sq.Select(
		"p.id",
		"p.firstname",
		"p.middlename",
		"p.lastname",
		"P.PROFILE_PIC",
		"p.phonenumber",
		"p.country",
		"p.address",
		"p.created_at",
		"p.bio",
		"p.email",
		"p.user_id",
		"r.role_type").
		From("profile AS P").
		Join("users U ON U.ID=P.USER_ID").
		Join("ROLE R ON R.ID=U.ROLE_ID").
		Where(sq.Eq{"P.user_id": id}).
		Where("p.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var profile domain.ProfileWithRole

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&profile.ID,
		&profile.FirstName,
		&profile.MiddleName,
		&profile.LastName,
		&profilePic,
		&phonenumber,
		&country,
		&address,
		&profile.CreatedAt,
		&bio,
		&profile.Email,
		&profile.UserID,
		&profile.RoleType,
	)

	if err != nil {
		return nil, err
	}

	if phonenumber.Valid {
		profile.PhoneNumber = phonenumber.String
	}
	if bio.Valid {
		profile.Bio = bio.String
	}
	if profilePic.Valid {
		profile.ProfilePic = profilePic.String
	}
	if country.Valid {
		profile.Country = country.String
	}
	if address.Valid {
		profile.Address = address.String
	}

	return &profile, nil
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
func (r *UserRepository) GetUserIdByProfileId(ctx context.Context, id uuid.UUID) (*uuid.UUID, error) {
	query, args, err := sq.Select("p.user_id").
		From("profile AS p").
		Where(sq.Eq{"p.id": id}).
		Where("p.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var userID *uuid.UUID

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&userID,
	)

	if err != nil {
		return nil, err
	}

	return userID, err
}
func (r *UserRepository) GetEmailFromUserID(ctx context.Context, id uuid.UUID) (string, error) {
	query, args, err := sq.Select("EMAIL").
		From("PROFILE AS P").
		Where(sq.Eq{"P.user_id": id}).
		Where("p.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return "", err
	}

	var email string

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&email,
	)

	if err != nil {
		return "", err
	}

	return email, err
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
		Set("linkedin", instructor.LinkedUrl).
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
		Columns("profile_id", "years_of_experience", "employment_status", "preferred_audience_level", "teaching_method").
		Values(profileId, instructor.YearsOfExperience, instructor.EmploymentStatus, audienceLevelsJSON, teachingMethodsJSON).
		Suffix("RETURNING id, years_of_experience, employment_status, preferred_audience_level, teaching_method").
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
func (r *UserRepository) UpdateInstructorRating(ctx context.Context, UserID uuid.UUID) error {
	query := `
		UPDATE instructor_profile ip
		SET instructor_rating = sub.avg_course_rating
		FROM profile p
		JOIN users u ON u.id = p.user_id
		JOIN (
			SELECT created_by, AVG(course_rating) AS avg_course_rating
			FROM courses
			GROUP BY created_by
		) sub ON sub.created_by = u.id
		WHERE ip.profile_id = p.id
		  AND u.id = $1;
	`

	_, err := r.DB.Exec(ctx, query, UserID)
	if err != nil {
		return fmt.Errorf("failed to update instructor rating: %w", err)
	}

	return nil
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
func (r *UserRepository) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		} else if err != nil {
			_ = tx.Rollback(ctx)
		} else {
			err = tx.Commit(ctx)
		}
	}()

	userQuery, userArgs, err := sq.
		Update("users").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": userID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build user delete query: %w", err)
	}

	if _, err = tx.Exec(ctx, userQuery, userArgs...); err != nil {
		return fmt.Errorf("failed to soft delete user: %w", err)
	}

	profileQuery, profileArgs, err := sq.
		Update("profile ").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"user_id": userID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build profile delete query: %w", err)
	}

	if _, err = tx.Exec(ctx, profileQuery, profileArgs...); err != nil {
		return fmt.Errorf("failed to soft delete profile: %w", err)
	}

	return nil
}

func (r *UserRepository) UpdateProfile(ctx context.Context, profile *domain.Profile) error {

	firstName := nullString(profile.FirstName)
	middleName := nullString(profile.MiddleName)
	lastName := nullString(profile.LastName)
	phoneNumber := nullString(profile.PhoneNumber)
	profilePic := nullString(profile.ProfilePic)
	bio := nullString(profile.Bio)
	website := nullString(profile.Website)
	linkedIn := nullString(profile.LinkedIn)
	address := nullString(profile.Address)
	country := nullString(profile.Country)

	query, args, err := sq.Update("profile p").
		Set("firstname", sq.Expr("COALESCE(?, firstname)", firstName)).
		Set("middlename", sq.Expr("COALESCE(?, middlename)", middleName)).
		Set("lastname", sq.Expr("COALESCE(?, lastname)", lastName)).
		Set("phonenumber", sq.Expr("COALESCE(?, phonenumber)", phoneNumber)).
		Set("profile_pic", sq.Expr("COALESCE(?, profile_pic)", profilePic)).
		Set("bio", sq.Expr("COALESCE(?, bio)", bio)).
		Set("website", sq.Expr("COALESCE(?, website)", website)).
		Set("linkedin", sq.Expr("COALESCE(?, linkedin)", linkedIn)).
		Set("address", sq.Expr("COALESCE(?, address)", address)).
		Set("country", sq.Expr("COALESCE(?, country)", country)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"p.user_id": profile.UserID}).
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

func (r *UserRepository) VerifyProfileByToken(ctx context.Context, token string) error {
	query, args, err := sq.
		Update("profile").
		Set("is_verified", true).
		From("otp").
		Where(sq.And{
			sq.Expr("profile.id = otp.customer_profile_id"),
			sq.Eq{"otp.token": token},
		}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return fmt.Errorf("error building SQL: %w", err)
	}

	_, execErr := r.DB.Exec(ctx, query, args...)
	if execErr != nil {
		return fmt.Errorf("error executing update: %w", execErr)
	}

	return nil
}

func (r *UserRepository) IsOTPTokenValid(ctx context.Context, token string) (bool, error) {
	query, args, err := sq.
		Select("1").
		From("otp").
		Where(
			sq.And{
				sq.Eq{"token": token},
				sq.GtOrEq{"expires_at": time.Now()},
			},
		).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return false, fmt.Errorf("failed to build SQL: %w", err)
	}

	var exists int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("failed to execute query: %w", err)
	}

	return true, nil
}

func (r *UserRepository) GetUnverifiedProfiles(ctx context.Context) ([]domain.Profile, error) {
	query, args, err := sq.
		Select("ID", "FIRSTNAME", "EMAIL").
		From("profile").
		Where(sq.Eq{"IS_VERIFIED": false}).
		Where("CREATED_AT <= NOW() - INTERVAL '1 month'").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("sql build error: %w", err)
	}

	rows, err := r.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []domain.Profile
	for rows.Next() {
		var p domain.Profile
		if err := rows.Scan(&p.ID, &p.FirstName, &p.Email); err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	return profiles, nil
}
func (r *UserRepository) GetInstructorStats(ctx context.Context, instructorID uuid.UUID) (*domain.InstructorStats, error) {
	query := sq.
		Select(
			"COALESCE(SUM(C.ENROLLED_STUDENT), 0) AS total_enrolled",
			"COUNT(*) FILTER (WHERE C.STATUS = 'published') AS published_courses",
			"COUNT(*) FILTER (WHERE C.STATUS = 'draft') AS draft_courses",
			"COALESCE(IP.INSTRUCTOR_RATING, 0) AS instructor_rating",
		).
		From("COURSES C").
		LeftJoin("PROFILE P ON P.USER_ID = C.CREATED_BY").
		LeftJoin("INSTRUCTOR_PROFILE IP ON IP.PROFILE_ID = P.ID").
		Where(sq.Eq{"C.CREATED_BY": instructorID}).
		GroupBy("IP.INSTRUCTOR_RATING").
		PlaceholderFormat(sq.Dollar)

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}
	fmt.Println(sqlStr, args)

	var stats domain.InstructorStats
	err = r.DB.QueryRow(ctx, sqlStr, args...).Scan(
		&stats.TotalEnrolled,
		&stats.PublishedCourses,
		&stats.DraftCourses,
		&stats.InstructorRating,
	)
	if err != nil {
		return nil, err
	}

	return &stats, nil
}
