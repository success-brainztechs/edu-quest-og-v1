package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
		Columns("token", "otp", "customer_profile_id", "expires_at", "used_at", "created_at", "updated_at", "phone_number").
		Values(otp.Token, otp.Otp, otp.CustomerProfileID, time.Now().Add(72*time.Hour), nil, time.Now(), time.Now(), otp.PhoneNumber).
		Suffix("RETURNING id, otp,token, customer_profile_id, expires_at, used_at, created_at, updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	err = ur.DB.QueryRow(ctx, query, args...).Scan(&otp.ID,
		&otp.Otp,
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
func (ur *UserRepository) DeleteExistingOTP(ctx context.Context, customerProfileID uuid.UUID, phoneNumber string) error {
	query, args, err := sq.
		Delete("otp").
		Where(sq.Eq{"customer_profile_id": customerProfileID}).
		Where(sq.Eq{"phone_number": phoneNumber}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return fmt.Errorf("error building delete query: %w", err)
	}

	_, err = ur.DB.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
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
func (ur *UserRepository) GetOtpCodeForMobileFromProfileID(ctx context.Context, id uuid.UUID) (*string, error) {
	query, args, err := sq.
		Select("otp").
		From("otp").
		Where(sq.Eq{"customer_profile_id": id}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	var token string
	err = ur.DB.QueryRow(ctx, query, args...).Scan(
		&token,
	)

	if err != nil {
		return nil, fmt.Errorf("error inserting OTP: %w", err)
	}
	return &token, nil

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
func (ur *UserRepository) UsePhoneOTP(ctx context.Context, otp string) error {
	query := `DELETE FROM otp WHERE otp = $1`
	_, err := ur.DB.Exec(ctx, query, otp)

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

func (ur *UserRepository) CreateEmptyInstructorProfile(ctx context.Context, profile_id uuid.UUID) error {

	query, args, err := sq.
		Insert("instructor_profile").
		Columns("profile_id", "years_of_experience", "preferred_audience_level", "teaching_method", "is_verified").
		Values(profile_id, "", []string{}, []string{}, false).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = ur.DB.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil

}

func (r *UserRepository) GetUserByUserName(ctx context.Context, email string) (*domain.User, error) {
	query, args, err := sq.
		Select("U.ID", "U.USERNAME", "U.PASSWORD", "U.ROLE_ID", "ROLE.ROLE_TYPE").
		From("users u").
		Join("role ON u.role_id = role.id").
		Where(sq.Eq{"u.username": email}).
		Where("u.deleted_at IS NULL").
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
func (r *UserRepository) GetUserByUserID(ctx context.Context, UserId uuid.UUID) (*domain.User, error) {
	query, args, err := sq.
		Select("U.ID", "U.USERNAME", "U.PASSWORD", "U.ROLE_ID", "ROLE.ROLE_TYPE").
		From("users u").
		Join("role ON u.role_id = role.id").
		Where(sq.Eq{"u.ID": UserId}).
		Where("u.deleted_at IS NULL").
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
	var phonenumberVerfication, emailVerification sql.NullBool
	var phonenumber, middlename, bio, profilePic, country, address sql.NullString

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
		"phone_number_verified",
		"email_verified",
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
		&middlename,
		&profile.LastName,
		&profilePic,
		&phonenumber,
		&country,
		&address,
		&profile.CreatedAt,
		&bio,
		&profile.Email,
		&profile.UserID,
		&phonenumberVerfication,
		&emailVerification,
		&profile.RoleType,
	)

	if err != nil {
		return nil, err
	}
	if phonenumberVerfication.Valid {
		profile.IsPhoneVerified = phonenumberVerfication.Bool
	}
	if emailVerification.Valid {
		profile.IsEmailVerified = emailVerification.Bool
	}
	if middlename.Valid {
		profile.MiddleName = middlename.String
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

func (r *UserRepository) GetBasicProfileByUserID(ctx context.Context, id *uuid.UUID) (*domain.ProfileWithRole, error) {

	var phonenumber sql.NullString

	query, args, err := sq.Select(
		"p.id",
		"p.phonenumber",
		"p.email").
		From("profile AS P").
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
func (r *UserRepository) GetUserIDFromInstructorProfileID(ctx context.Context, id *uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.Select("P.USER_ID").
		From("INSTRUCTOR_PROFILE IP").
		LeftJoin("PROFILE P ON P.ID = IP.PROFILE_ID").
		Where(sq.Eq{"IP.ID": id}).
		Where("p.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return uuid.Nil, err
	}

	var userID uuid.UUID

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&userID,
	)

	if err != nil {
		return uuid.Nil, err
	}

	return userID, nil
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
	query, args, err := sq.
		Select("EMAIL").
		From("PROFILE AS P").
		Where(sq.Eq{"P.user_id": id}).
		Where("p.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return "", err
	}
	fmt.Println("query", query)
	fmt.Println("args", args)

	var email string

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&email,
	)

	if err != nil {
		return "", err
	}

	return email, err
}
func (r *UserRepository) GetEmailFromProfileID(ctx context.Context, id uuid.UUID) (string, error) {
	query, args, err := sq.
		Select("EMAIL").
		From("PROFILE AS P").
		LeftJoin("iNSTRUCTOR_PROFILE IP ON IP.PROFILE_ID = P.ID").
		Where(sq.Eq{"IP.id": id}).
		Where("p.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	fmt.Println(query)
	fmt.Println(args...)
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
	query, args, err := sq.
		Select("ip.id").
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
func (r *UserRepository) GetInstructorRevenuefromInstructorProfileId(ctx context.Context, id uuid.UUID) (*float64, error) {
	query, args, err := sq.
		Select("INSTRUCTOR_AVAILABLE_REVENUE").
		From("instructor_profile AS ip").
		Where(sq.Eq{"ip.id": id}).
		Where("ip.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var revenue *float64

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&revenue,
	)

	if err != nil {
		return nil, err
	}

	return revenue, err
}
func (r *UserRepository) GetInstructorProfileIDFromCourseID(ctx context.Context, courseID uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Select("IP.id").
		From("instructor_profile IP").
		LeftJoin("profile P ON P.id = IP.profile_id").
		LeftJoin("users U ON U.id = P.user_id").
		LeftJoin("courses C ON C.created_by = U.id").
		Where("IP.deleted_at IS NULL").
		Where(sq.Eq{"C.id": courseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to build query: %w", err)
	}

	var instructorProfileID uuid.UUID
	err = r.DB.QueryRow(ctx, query, args...).Scan(&instructorProfileID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, fmt.Errorf("no instructor profile found for course_id: %s", courseID)
		}
		return uuid.Nil, fmt.Errorf("failed to fetch instructor profile id: %w", err)
	}

	return instructorProfileID, nil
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
		Update("instructor_profile").
		Set("years_of_experience", instructor.YearsOfExperience).
		Set("employment_status", instructor.EmploymentStatus).
		Set("preferred_audience_level", audienceLevelsJSON).
		Set("teaching_method", teachingMethodsJSON).
		Where(sq.Eq{"profile_id": profileId}).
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

func (r *UserRepository) UpdateInstructorPricing(ctx context.Context, pricing *domain.Pricing, profileId uuid.UUID) error {

	// In this case the profileId is not the id of profile table but id of instructor_profile table
	query, args, err := sq.
		Update("pricing").
		Set("hourly_base_rate", pricing.HourlyBaseRate).
		Set("trial_class_rate", pricing.TrialClassRate).
		Set("multi_session_discount", pricing.MultiSessionDiscount).
		Where(sq.Eq{"instructor_profile_id": profileId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}
	_, execErr := r.DB.Exec(ctx, query, args...)

	if execErr != nil {

		return execErr
	}
	return nil
}

func (r *UserRepository) CheckIfPricingExists(ctx context.Context, profileId uuid.UUID) bool {
	query, _, err := sq.Select("EXISTS(SELECT 1 FROM pricing WHERE instructor_profile_id = ? AND deleted_at IS NULL)").
		PlaceholderFormat(sq.Dollar).ToSql()

	if err != nil {
		return false
	}

	var exists bool

	err = r.DB.QueryRow(ctx, query, profileId).Scan(&exists)
	if err != nil {
		return false
	}

	if exists {
		return true
	}

	return false
}

func (r *UserRepository) GetInstructorPricing(ctx context.Context, profileId uuid.UUID) (*domain.Pricing, error) {

	// In this case the profileId is not the id of profile table but id of instructor_profile table
	query, args, err := sq.
		Select("hourly_base_rate", "trial_class_rate", "multi_session_discount").
		From("pricing").
		Where(sq.Eq{"instructor_profile_id": profileId}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var pricing domain.Pricing

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&pricing.HourlyBaseRate,
		&pricing.TrialClassRate,
		&pricing.MultiSessionDiscount,
	)

	if err != nil {
		return nil, err
	}

	return &pricing, nil
}

func (r *UserRepository) UpdateInstructorRating(ctx context.Context, rating *domain.AvgInstructorRating) error {
	query, args, err := sq.
		Update("instructor_profile").
		Set("instructor_rating", rating.AvgInstructorRating).
		Where(sq.Eq{"id": rating.InstructorID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return err
	}
	_, execErr := r.DB.Exec(ctx, query, args...)

	if execErr != nil {

		return execErr
	}
	return nil

}
func (r *UserRepository) UpdateRating(ctx context.Context, rating *domain.AvgSessionInstructorRating) error {
	query, args, err := sq.
		Update("instructor_profile").
		Set("instructor_rating", rating.AvgInstructorRating).
		Set("session_rating", rating.AvgSessionRating).
		Where(sq.Eq{"id": rating.InstructorID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return err
	}
	_, execErr := r.DB.Exec(ctx, query, args...)

	if execErr != nil {

		return execErr
	}
	return nil

}

func (r *UserRepository) IsInstructorVideoAvailable(ctx context.Context, id uuid.UUID) (bool, error) {
	query, _, err := sq.
		Select("EXISTS (SELECT 1 FROM instructor_intro_videos WHERE instructor_profile_id = ?)").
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

func (r *UserRepository) InsertInstructorIntroVideoId(ctx context.Context, video_id uuid.UUID, profileId uuid.UUID) error {
	query, args, err := sq.
		Update("instructor_profile").
		Set("video_id", video_id).
		Where(sq.Eq{"id": profileId}).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&profileId,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) CreateNewInstructorIntro(ctx context.Context, video_url string, upload_id string, profile_id uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Insert("instructor_intro_videos").
		Columns("instructor_profile_id", "introduction_video_url", "upload_id").
		Values(profile_id, video_url, upload_id).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	var newVideoId uuid.UUID
	if err != nil {
		return uuid.Nil, err
	}
	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&newVideoId,
	)

	if err != nil {
		return uuid.Nil, err
	}
	return newVideoId, nil
}

func (r *UserRepository) InsertInstructorVideoUrl(ctx context.Context, video_url string, upload_id string, profileId uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Update("instructor_intro_videos").
		Set("introduction_video_url", video_url).
		Set("upload_id", upload_id).
		Where(sq.Eq{"instructor_profile_id": profileId}).
		Where("deleted_at IS NULL").
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	var video_id uuid.UUID

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&video_id,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to scan inserted video url: %w", err)
	}

	return video_id, nil
}

func (r *UserRepository) IsAvailable(ctx context.Context, profileID uuid.UUID, day string) (bool, error) {
	query, _, err := sq.
		Select("EXISTS (SELECT 1 FROM availability WHERE instructor_profile_id = ? AND day = ?)").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return false, err
	}

	var exists bool
	err = r.DB.QueryRow(ctx, query, profileID, day).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
func (r *UserRepository) GetAvailibilityFromProfileID(ctx context.Context, profileID uuid.UUID, day string) (*uuid.UUID, error) {
	query, args, err := sq.
		Select("id").
		From("availability").
		Where(sq.Eq{"instructor_profile_id": profileID}).
		Where(sq.Eq{"day": day}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}
	var availableId uuid.UUID
	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&availableId,
	)
	if err != nil {
		return nil, err
	}
	return &availableId, nil

}
func (r *UserRepository) InsertInstructorAvailability(ctx context.Context, availability *domain.InstructorAvailability, profileId uuid.UUID) (*domain.InstructorAvailability, error) {
	availabilityJSON, err := json.Marshal(availability.Availability)
	if err != nil {

		return nil, err
	}

	query, args, err := sq.
		Insert("availability").
		Columns("timezone", "day", "availability_data", "instructor_profile_id").
		Values(availability.Timezone, availability.Day, availabilityJSON, profileId).
		Suffix("RETURNING  timezone, day, availability_data, instructor_profile_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var availabilityRaw []byte
	var inserted domain.InstructorAvailability

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&inserted.Timezone,
		&inserted.Day,
		&availabilityRaw,
		&profileId,
	)
	if err != nil {

		return nil, err
	}

	if err := json.Unmarshal(availabilityRaw, &inserted.Availability); err != nil {

		return nil, err
	}

	return &inserted, nil
}
func (r *UserRepository) UpdateInstructorAvailability(ctx context.Context, availability *domain.InstructorAvaiabilityWithProfileID) (*domain.InstructorAvaiabilityWithProfileID, error) {
	availabilityJSON, err := json.Marshal(availability.Availability)
	if err != nil {
		return nil, err
	}

	query, args, err := sq.
		Update("availability").
		Set("timezone", availability.Timezone).
		Set("availability_data", availabilityJSON).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"instructor_profile_id": availability.TutorID}).
		Where(sq.Eq{"day": availability.Day}).
		Suffix("RETURNING  day,timezone, availability_data, instructor_profile_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var availabilityRaw []byte
	var inserted domain.InstructorAvaiabilityWithProfileID

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&inserted.Day,
		&inserted.Timezone,
		&availabilityRaw,
		&inserted.TutorID,
	)
	if err != nil {

		return nil, err
	}

	if err := json.Unmarshal(availabilityRaw, &inserted.Availability); err != nil {
		return nil, err
	}

	return &inserted, nil
}

func (r *UserRepository) DeleteInstructorAvailabilityByDay(ctx context.Context, day string) error {
	query, args, err := sq.Delete("AVAILABILITY").
		Where(sq.Eq{"day": day}).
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

func (r *UserRepository) DeleteInstructorAvailability(ctx context.Context, ID uuid.UUID) error {
	query, args, err := sq.Delete("AVAILABILITY").
		Where(sq.Eq{"id": ID}).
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
func (r *UserRepository) GetInstructorAvailability(ctx context.Context, tutorID uuid.UUID) ([]*domain.InstructorAvaiabilityWithProfileID, error) {

	query, args, err := sq.
		Select("id", "TIMEZONE", "AVAILABILITY_DATA", "DAY").
		From("AVAILABILITY").
		Where(sq.Eq{"INSTRUCTOR_PROFILE_ID": tutorID}).
		Where("DELETED_AT IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var availabilityRaw []byte

	rows, err := r.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*domain.InstructorAvaiabilityWithProfileID
	for rows.Next() {
		var result domain.InstructorAvaiabilityWithProfileID
		if err := rows.Scan(
			&result.Id,
			&result.Timezone,
			&availabilityRaw,
			&result.Day,
		); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(availabilityRaw, &result.Availability); err != nil {

			return nil, err
		}
		results = append(results, &result)
	}
	return results, nil

}

func (r *UserRepository) UpdateInsertInstructorAvailability(ctx context.Context, availability *domain.InstructorAvaiabilityWithProfileID) (*domain.InstructorAvaiabilityWithProfileID, error) {

	availabilityJSON, err := json.Marshal(availability.Availability)
	if err != nil {

		return nil, err
	}

	query, args, err := sq.
		Insert("availability").
		Columns("timezone", "day", "availability_data", "instructor_profile_id").
		Values(availability.Timezone, availability.Day, availabilityJSON, availability.TutorID).
		Suffix("RETURNING  timezone, day, availability_data, instructor_profile_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var availabilityRaw []byte
	var inserted domain.InstructorAvaiabilityWithProfileID

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&inserted.Timezone,
		&inserted.Day,
		&availabilityRaw,
		&availability.TutorID,
	)
	if err != nil {

		return nil, err
	}

	if err := json.Unmarshal(availabilityRaw, &inserted.Availability); err != nil {

		return nil, err
	}

	return &inserted, nil
}

func (r *UserRepository) UpdateMuxData(ctx context.Context, video *domain.IntroVideo) (*domain.IntroVideo, error) {

	query, args, err := r.DB.QueryBuilder.Update("instructor_intro_videos").
		Set("asset_id", sq.Expr("COALESCE(?, asset_id)", video.AssetID)).
		Set("playback_id", video.PlaybackID).
		Set("duration", video.Duration).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"upload_id": video.UploadID}).
		Where("deleted_at IS NULL").
		Suffix("RETURNING id,asset_id,playback_id,duration").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	// Execute the query
	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&video.ID,
		&video.AssetID,
		&video.PlaybackID,
		&video.Duration,
	)

	if err != nil {
		return nil, err
	}

	return video, nil
}

func (r *UserRepository) GetCompleteInstructorProfileByUserId(ctx context.Context, userId uuid.UUID) (*domain.InstructorProfileAggregate, error) {
	query := `
		SELECT
	IP.PROFILE_ID,
	P.PROFILE_PIC,
	P.FIRSTNAME,
	P.MIDDLENAME,
	P.LASTNAME,
	P.EMAIL,
	P.PHONENUMBER,
	P.DATE_OF_BIRTH,
	P.ADDRESS,
	P.COUNTRY,
	P.BIO,
	V.ID AS VIDEO_ID,
	V.INTRODUCTION_VIDEO_URL,
	V.UPLOAD_ID,
	V.ASSET_ID,
	V.PLAYBACK_ID,
	V.DURATION,
	IP.YEARS_OF_EXPERIENCE,
	IP.EMPLOYMENT_STATUS,
	IP.PREFERRED_AUDIENCE_LEVEL,
	IP.TEACHING_METHOD,
	P.LINKEDIN,
	PR.HOURLY_BASE_RATE,
	PR.TRIAL_CLASS_RATE,
	PR.MULTI_SESSION_DISCOUNT,
	CASE
		WHEN COUNT(L.NAME) = 0 THEN '[]'
		ELSE JSON_AGG(
			DISTINCT JSONB_BUILD_OBJECT('id', L.ID, 'name', L.NAME)
		)
	END AS LANGUAGES,
	CASE
		WHEN COUNT(CAT.NAME) = 0 THEN '[]'
		ELSE JSON_AGG(
			DISTINCT JSONB_BUILD_OBJECT('id', CAT.ID, 'name', CAT.NAME)
		)
	END AS CATEGORIES,
	A.TIMEZONE,
	CASE
		WHEN COUNT(A.INSTRUCTOR_PROFILE_ID) = 0 THEN '[]'
		ELSE JSON_AGG(
			DISTINCT JSONB_BUILD_OBJECT(
				'type',
				A.DAY,
				'available_time',
				COALESCE(A.AVAILABILITY_DATA, '[]'::JSONB)
			)
		)
	END AS AVAILABILITY,
	CASE
		WHEN COUNT(C.CERTIFICATE_NAME) = 0 THEN '[]'
		ELSE JSON_AGG(
			DISTINCT JSONB_BUILD_OBJECT(
				'id',
				C.ID,
				'subject',
				C.SUBJECT_NAME,
				'certificate_name',
				C.CERTIFICATE_NAME,
				'description',
				C.DESCRIPTION,
				'issued_by',
				C.ISSUED_BY,
				'from_year',
				C.FROM_YEAR,
				'to_year',
				C.TO_YEAR,
				'certificate_file_url',
				C.PDF_URL
			)
		)
	END AS CERTIFICATIONS,
	CASE
		WHEN COUNT(EDU.DEGREE) = 0 THEN '[]'
		ELSE JSON_AGG(
			DISTINCT JSONB_BUILD_OBJECT(
				'id',
				EDU.ID,
				'university',
				EDU.UNIVERSITY,
				'degree',
				EDU.DEGREE,
				'specialization',
				EDU.SPECIALIZATION,
				'from_year',
				EDU.FROM_YEAR,
				'to_year',
				EDU.TO_YEAR,
				'degree_certificate_url',
				EDU.PDF_URL
			)
		)
	END AS EDUCATION
FROM
	INSTRUCTOR_PROFILE IP
	LEFT JOIN PROFILE P ON IP.PROFILE_ID = P.ID
	LEFT JOIN INSTRUCTOR_LANGUAGES IL ON IL.INSTRUCTOR_PROFILE_ID = IP.ID
	LEFT JOIN CERTIFICATION C ON C.INSTRUCTOR_PROFILE_ID = IP.ID
	LEFT JOIN EDUCATION EDU ON EDU.INSTRUCTOR_PROFILE_ID = IP.ID
	LEFT JOIN AVAILABILITY A ON A.INSTRUCTOR_PROFILE_ID = IP.ID
	LEFT JOIN INSTRUCTOR_COURSE_CATEGORIES ICC ON ICC.INSTRUCTOR_PROFILE_ID = IP.ID
	LEFT JOIN PRICING PR ON PR.INSTRUCTOR_PROFILE_ID = IP.ID
	LEFT JOIN LANGUAGE L ON L.ID = IL.LANGUAGE_ID
	LEFT JOIN COURSE_CATEGORY CAT ON CAT.ID = ICC.COURSE_CATEGORY_ID
	LEFT JOIN USERS U ON U.ID = P.USER_ID
	LEFT JOIN INSTRUCTOR_INTRO_VIDEOS V ON V.INSTRUCTOR_PROFILE_ID = IP.ID
WHERE
	U.ID = $1
	AND P.DELETED_AT IS NULL
	AND IL.DELETED_AT IS NULL
	AND ICC.DELETED_AT IS NULL
	AND C.DELETED_AT IS NULL
	AND EDU.DELETED_AT IS NULL
	AND V.DELETED_AT IS NULL
GROUP BY
    IP.PROFILE_ID,
    IP.YEARS_OF_EXPERIENCE,
    IP.EMPLOYMENT_STATUS,
    IP.PREFERRED_AUDIENCE_LEVEL,
    IP.TEACHING_METHOD,
    P.PROFILE_PIC,
    P.FIRSTNAME,
    P.MIDDLENAME,
    P.LASTNAME,
    P.DATE_OF_BIRTH,
    P.EMAIL,
    P.PHONENUMBER,
    P.BIO,
    P.ADDRESS,
    P.COUNTRY,
    P.LINKEDIN,
    PR.HOURLY_BASE_RATE,
    PR.TRIAL_CLASS_RATE,
    PR.MULTI_SESSION_DISCOUNT,
    A.TIMEZONE,
    V.ID,
    V.INTRODUCTION_VIDEO_URL,
    V.UPLOAD_ID,
    V.ASSET_ID,
    V.PLAYBACK_ID,
    V.DURATION
`

	row := r.DB.QueryRow(ctx, query, userId)
	var availabilityRaw []byte
	var profile domain.InstructorProfileAggregate
	var middlename sql.NullString
	var dateOfBirth sql.NullString
	var preferredAudienceLevelRaw sql.NullString
	var teachingMethodsRaw sql.NullString
	var linkedinUrl sql.NullString
	var languagesJSON, categoriesJSON, certificateJSON, educationJSON []byte
	//var availabilityRaw sql.NullString
	var timeZone sql.NullString
	var profilePIC, bio, country, address sql.NullString
	var hourlyRate, trialClassRate, multiSessionDiscount sql.NullFloat64
	var yearsOfExperience, employmentStatus sql.NullString
	var videoID, introVideoURL, uploadID, assetID, playbackID sql.NullString
	var duration sql.NullFloat64

	err := row.Scan(
		&profile.BasicInfo.Id,
		&profilePIC,
		&profile.BasicInfo.FirstName,
		&middlename,
		&profile.BasicInfo.LastName,
		&profile.BasicInfo.Email,
		&profile.BasicInfo.PhoneNumber,
		&dateOfBirth,
		&address,
		&country,
		&bio,
		&videoID,
		&introVideoURL,
		&uploadID,
		&assetID,
		&playbackID,
		&duration,
		&yearsOfExperience,
		&employmentStatus,
		&preferredAudienceLevelRaw,
		&teachingMethodsRaw,
		&linkedinUrl,
		&hourlyRate,
		&trialClassRate,
		&multiSessionDiscount,
		&languagesJSON,
		&categoriesJSON,
		&timeZone,
		&availabilityRaw,
		&certificateJSON,
		&educationJSON,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("data not found for userID: %s", userId)
		}
		return nil, fmt.Errorf("failed to scan complete instructor profile %w", err)
	}

	//null case handling for profile PIC
	if profilePIC.Valid {
		profile.BasicInfo.ProfilePic = profilePIC.String
	}

	// null case handling for middle name
	if middlename.Valid {
		profile.BasicInfo.MiddleName = middlename.String
	}

	// null case handling for date of birth
	if dateOfBirth.Valid {
		profile.BasicInfo.DateOfBirth = dateOfBirth.String
	}

	// null case handling for address
	if address.Valid {
		profile.BasicInfo.Address = address.String
	}

	// null case handling for country
	if country.Valid {
		profile.BasicInfo.Country = country.String
	}

	// null case handling for country
	if bio.Valid {
		profile.AboutAndSkills.Bio = bio.String
	}

	//null case handling for video id
	if videoID.Valid {
		profile.AboutAndSkills.Video = domain.IntroVideo{
			ID:                   videoID.String,
			IntroductionVideoURL: introVideoURL.String,
			UploadID:             uploadID.String,
			AssetID:              assetID.String,
			PlaybackID:           playbackID.String,
			Duration:             duration.Float64,
		}
	}

	// null case handling for introduction video URL
	if introVideoURL.Valid {
		profile.AboutAndSkills.IntroductionVideoUrl = introVideoURL.String
	}

	// null case handling for years of experience
	if yearsOfExperience.Valid {
		profile.AboutAndSkills.YearsOfExperience = yearsOfExperience.String
	}

	// null case handling for employment status
	if employmentStatus.Valid {
		profile.AboutAndSkills.EmploymentStatus = employmentStatus.String
	}

	// handling the jsonb type of preferred audience level
	if preferredAudienceLevelRaw.Valid && preferredAudienceLevelRaw.String != "" {
		if err := json.Unmarshal([]byte(preferredAudienceLevelRaw.String), &profile.AboutAndSkills.PreferredAudienceLevel); err != nil {
			return nil, fmt.Errorf("failed to unmarshal preferred audience level json: %w", err)
		}
	}

	// handling the jsonb type of teaching methods
	if teachingMethodsRaw.Valid && teachingMethodsRaw.String != "" {
		if err := json.Unmarshal([]byte(teachingMethodsRaw.String), &profile.AboutAndSkills.TeachingMethod); err != nil {
			return nil, fmt.Errorf("failed to unmarshal teaching methods json: %w", err)
		}
	}

	//handling null string case of timezone
	if timeZone.Valid {
		profile.Availability.Timezone = timeZone.String
	}

	// handling null string case of linked in url
	if linkedinUrl.Valid {
		profile.AboutAndSkills.Linkedin = linkedinUrl.String
	}

	// handling null float case of hourly rate
	if hourlyRate.Valid {
		profile.Pricing.HourlyBaseRate = hourlyRate.Float64
	}

	// handilng the null float case of trial class rate
	if trialClassRate.Valid {
		profile.Pricing.TrialClassRate = trialClassRate.Float64
	}

	// multisession discount
	if multiSessionDiscount.Valid {
		profile.Pricing.MultiSessionDiscount = multiSessionDiscount.Float64
	}

	// Parse languages JSON
	if string(languagesJSON) != "[]" && len(languagesJSON) > 0 {
		err = json.Unmarshal(languagesJSON, &profile.AboutAndSkills.Languages)
		if err != nil {
			return nil, fmt.Errorf("failed to parse languages JSON: %w", err)
		}
	}

	// Parse categories JSON
	if string(categoriesJSON) != "[]" && len(categoriesJSON) > 0 {
		err = json.Unmarshal(categoriesJSON, &profile.AboutAndSkills.Categories)
		if err != nil {
			return nil, fmt.Errorf("failed to parse categories JSON: %w", err)
		}
	}

	// Parse certifications JSON
	if string(certificateJSON) != "[]" && len(certificateJSON) > 0 {
		err = json.Unmarshal(certificateJSON, &profile.Certifications)
		if err != nil {
			return nil, fmt.Errorf("failed to parse certifications JSON: %w", err)
		}
	}

	// Parse education JSON
	if string(educationJSON) != "[]" && len(educationJSON) > 0 {
		err = json.Unmarshal(educationJSON, &profile.Educations)
		if err != nil {
			return nil, fmt.Errorf("failed to parse education JSON: %w", err)
		}
	}

	//handling availability
	if err := json.Unmarshal(availabilityRaw, &profile.Availability.Availability); err != nil {
		return nil, err
	}

	return &profile, nil
}

func (r *UserRepository) GetInstructorDetailsByInstructorProfileId(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfileAggregate, error) {
	query := ` SELECT
    IP.PROFILE_ID,
    P.PROFILE_PIC,
    P.EMAIL_VERIFIED,
    P.PHONE_NUMBER_VERIFIED,
    P.FIRSTNAME,
    P.MIDDLENAME,
    P.LASTNAME,
    P.EMAIL,
    P.PHONENUMBER,
    P.DATE_OF_BIRTH,
    P.ADDRESS,
    P.COUNTRY,
    P.BIO,
    IP.CREATED_AT,
    V.ID AS VIDEO_ID,
    V.INTRODUCTION_VIDEO_URL,
    V.UPLOAD_ID,
    V.ASSET_ID,
    V.PLAYBACK_ID,
    V.DURATION,
    IP.YEARS_OF_EXPERIENCE,
    IP.EMPLOYMENT_STATUS,
    IP.PREFERRED_AUDIENCE_LEVEL,
    IP.TEACHING_METHOD,
    IP.IS_VERIFIED,
    P.LINKEDIN,
    PR.HOURLY_BASE_RATE,
    PR.TRIAL_CLASS_RATE,
    PR.MULTI_SESSION_DISCOUNT,
    CASE
        WHEN COUNT(L.NAME) = 0 THEN '[]'
        ELSE JSON_AGG(
            DISTINCT JSONB_BUILD_OBJECT('id', L.ID, 'name', L.NAME)
        )
    END AS LANGUAGES,
    CASE
        WHEN COUNT(CAT.NAME) = 0 THEN '[]'
        ELSE JSON_AGG(
            DISTINCT JSONB_BUILD_OBJECT('id', CAT.ID, 'name', CAT.NAME)
        )
    END AS CATEGORIES,
    CASE
        WHEN COUNT(A.INSTRUCTOR_PROFILE_ID) = 0 THEN '[]'
        ELSE JSON_AGG(
            DISTINCT JSONB_BUILD_OBJECT(
                'day',
                A.DAY,
                'available_time',
                COALESCE(A.AVAILABILITY_DATA, '[]'::JSONB)
            )
        )
    END AS AVAILABILITY,
    CASE
        WHEN COUNT(C.CERTIFICATE_NAME) = 0 THEN '[]'
        ELSE JSON_AGG(
            DISTINCT JSONB_BUILD_OBJECT(
                'id',
                C.ID,
                'subject',
                C.SUBJECT_NAME,
                'certificate_name',
                C.CERTIFICATE_NAME,
                'description',
                C.DESCRIPTION,
                'issued_by',
                C.ISSUED_BY,
                'from_year',
                C.FROM_YEAR,
                'to_year',
                C.TO_YEAR,
                'certificate_file_url',
                C.PDF_URL
            )
        )
    END AS CERTIFICATIONS,
    CASE
        WHEN COUNT(EDU.DEGREE) = 0 THEN '[]'
        ELSE JSON_AGG(
            DISTINCT JSONB_BUILD_OBJECT(
                'id',
                EDU.ID,
                'university',
                EDU.UNIVERSITY,
                'degree',
                EDU.DEGREE,
                'specialization',
                EDU.SPECIALIZATION,
                'from_year',
                EDU.FROM_YEAR,
                'to_year',
                EDU.TO_YEAR,
                'degree_certificate_url',
                EDU.PDF_URL
            )
        )
    END AS EDUCATION
FROM
    INSTRUCTOR_PROFILE IP
    LEFT JOIN PROFILE P ON IP.PROFILE_ID = P.ID
    LEFT JOIN INSTRUCTOR_LANGUAGES IL ON IL.INSTRUCTOR_PROFILE_ID = IP.ID
    LEFT JOIN CERTIFICATION C ON C.INSTRUCTOR_PROFILE_ID = IP.ID
    LEFT JOIN EDUCATION EDU ON EDU.INSTRUCTOR_PROFILE_ID = IP.ID
    LEFT JOIN AVAILABILITY A ON A.INSTRUCTOR_PROFILE_ID = IP.ID
    LEFT JOIN INSTRUCTOR_COURSE_CATEGORIES ICC ON ICC.INSTRUCTOR_PROFILE_ID = IP.ID
    LEFT JOIN PRICING PR ON PR.INSTRUCTOR_PROFILE_ID = IP.ID
    LEFT JOIN LANGUAGE L ON L.ID = IL.LANGUAGE_ID
    LEFT JOIN COURSE_CATEGORY CAT ON CAT.ID = ICC.COURSE_CATEGORY_ID
    LEFT JOIN USERS U ON U.ID = P.USER_ID
    LEFT JOIN INSTRUCTOR_INTRO_VIDEOS V ON V.INSTRUCTOR_PROFILE_ID = IP.ID
WHERE
    IP.ID = $1
    AND P.DELETED_AT IS NULL
    AND IL.DELETED_AT IS NULL
    AND ICC.DELETED_AT IS NULL
    AND C.DELETED_AT IS NULL
    AND EDU.DELETED_AT IS NULL
GROUP BY
    IP.PROFILE_ID,
    IP.YEARS_OF_EXPERIENCE,
    IP.EMPLOYMENT_STATUS,
    IP.PREFERRED_AUDIENCE_LEVEL,
    IP.TEACHING_METHOD,
    IP.IS_VERIFIED,
    P.PROFILE_PIC,
    P.FIRSTNAME,
    P.MIDDLENAME,
    P.LASTNAME,
    P.DATE_OF_BIRTH,
    P.EMAIL,
    P.PHONENUMBER,
    P.BIO,
    P.ADDRESS,
    P.COUNTRY,
    P.LINKEDIN,
    PR.HOURLY_BASE_RATE,
    P.EMAIL_VERIFIED,
    P.PHONE_NUMBER_VERIFIED,
    PR.TRIAL_CLASS_RATE,
    PR.MULTI_SESSION_DISCOUNT,
    IP.CREATED_AT,
    V.ID,
    V.INTRODUCTION_VIDEO_URL,
    V.UPLOAD_ID,
    V.ASSET_ID,
    V.PLAYBACK_ID,
    V.DURATION
`
	var emailVerfied, phoneVerified sql.NullBool
	var availabilityRaw []byte
	var profile domain.InstructorProfileAggregate
	var middlename sql.NullString
	var dateOfBirth sql.NullString
	var preferredAudienceLevelRaw sql.NullString
	var teachingMethodsRaw sql.NullString
	var linkedinUrl sql.NullString
	var languagesJSON, categoriesJSON, certificateJSON, educationJSON []byte
	var profilePIC, bio, country, address sql.NullString
	var hourlyRate, trialClassRate, multiSessionDiscount sql.NullFloat64
	var yearsOfExperience, employmentStatus sql.NullString
	var isVerfied sql.NullBool
	var videoID, introVideoURL, uploadID, assetID, playbackID sql.NullString
	var duration sql.NullFloat64
	row := r.DB.QueryRow(ctx, query, profileID)
	err := row.Scan(
		&profile.BasicInfo.Id,
		&profilePIC,
		&emailVerfied,
		&phoneVerified,
		&profile.BasicInfo.FirstName,
		&middlename,
		&profile.BasicInfo.LastName,
		&profile.BasicInfo.Email,
		&profile.BasicInfo.PhoneNumber,
		&dateOfBirth,
		&address,
		&country,
		&bio,
		&profile.BasicInfo.Created_At,
		&videoID,
		&introVideoURL,
		&uploadID,
		&assetID,
		&playbackID,
		&duration,
		&yearsOfExperience,
		&employmentStatus,
		&preferredAudienceLevelRaw,
		&teachingMethodsRaw,
		&isVerfied,
		&linkedinUrl,
		&hourlyRate,
		&trialClassRate,
		&multiSessionDiscount,
		&languagesJSON,
		&categoriesJSON,
		&availabilityRaw,
		&certificateJSON,
		&educationJSON,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("data not found for userID: %s", profileID)
		}
		return nil, fmt.Errorf("failed to scan complete instructor profile %w", err)
	}
	//null case handling for video id
	if videoID.Valid {
		profile.AboutAndSkills.Video = domain.IntroVideo{
			ID:                   videoID.String,
			IntroductionVideoURL: introVideoURL.String,
			UploadID:             uploadID.String,
			AssetID:              assetID.String,
			PlaybackID:           playbackID.String,
			Duration:             duration.Float64,
		}
	}
	//null case handling for profile PIC
	if profilePIC.Valid {
		profile.BasicInfo.ProfilePic = profilePIC.String
	}
	if emailVerfied.Valid {
		profile.BasicInfo.EmailVerified = emailVerfied.Bool
	}
	if phoneVerified.Valid {
		profile.BasicInfo.PhoneVerified = phoneVerified.Bool
	}
	// null case handling for middle name
	if middlename.Valid {
		profile.BasicInfo.MiddleName = middlename.String
	}
	// null case handling for date of birth
	if dateOfBirth.Valid {
		profile.BasicInfo.DateOfBirth = dateOfBirth.String
	}
	// null case handling for address
	if address.Valid {
		profile.BasicInfo.Address = address.String
	}
	// null case handling for country
	if country.Valid {
		profile.BasicInfo.Country = country.String
	}
	// null case handling for country
	if bio.Valid {
		profile.AboutAndSkills.Bio = bio.String
	}
	// null case handling for introduction video URL
	if introVideoURL.Valid {
		profile.AboutAndSkills.IntroductionVideoUrl = introVideoURL.String
	}
	if isVerfied.Valid {
		profile.BasicInfo.IsVerified = isVerfied.Bool
	}
	// null case handling for years of experience
	if yearsOfExperience.Valid {
		profile.AboutAndSkills.YearsOfExperience = yearsOfExperience.String
	}
	// null case handling for employment status
	if employmentStatus.Valid {
		profile.AboutAndSkills.EmploymentStatus = employmentStatus.String
	}
	// handling the jsonb type of preferred audience level
	if preferredAudienceLevelRaw.Valid && preferredAudienceLevelRaw.String != "" {
		if err := json.Unmarshal([]byte(preferredAudienceLevelRaw.String), &profile.AboutAndSkills.PreferredAudienceLevel); err != nil {
			return nil, fmt.Errorf("failed to unmarshal preferred audience level json: %w", err)
		}
	}
	// handling the jsonb type of teaching methods
	if teachingMethodsRaw.Valid && teachingMethodsRaw.String != "" {
		if err := json.Unmarshal([]byte(teachingMethodsRaw.String), &profile.AboutAndSkills.TeachingMethod); err != nil {
			return nil, fmt.Errorf("failed to unmarshal teaching methods json: %w", err)
		}
	}
	// handling null string case of linked in url
	if linkedinUrl.Valid {
		profile.AboutAndSkills.Linkedin = linkedinUrl.String
	}
	// handling null float case of hourly rate
	if hourlyRate.Valid {
		profile.Pricing.HourlyBaseRate = hourlyRate.Float64
	}
	// handilng the null float case of trial class rate
	if trialClassRate.Valid {
		profile.Pricing.TrialClassRate = trialClassRate.Float64
	}
	// multisession discount
	if multiSessionDiscount.Valid {
		profile.Pricing.MultiSessionDiscount = multiSessionDiscount.Float64
	}
	// Parse languages JSON
	if string(languagesJSON) != "[]" && len(languagesJSON) > 0 {
		err = json.Unmarshal(languagesJSON, &profile.AboutAndSkills.Languages)
		if err != nil {
			return nil, fmt.Errorf("failed to parse languages JSON: %w", err)
		}
	}
	// Parse categories JSON
	if string(categoriesJSON) != "[]" && len(categoriesJSON) > 0 {
		err = json.Unmarshal(categoriesJSON, &profile.AboutAndSkills.Categories)
		if err != nil {
			return nil, fmt.Errorf("failed to parse categories JSON: %w", err)
		}
	}
	// Parse certifications JSON
	if string(certificateJSON) != "[]" && len(certificateJSON) > 0 {
		err = json.Unmarshal(certificateJSON, &profile.Certifications)
		if err != nil {
			return nil, fmt.Errorf("failed to parse certifications JSON: %w", err)
		}
	}
	// Parse education JSON
	if string(educationJSON) != "[]" && len(educationJSON) > 0 {
		err = json.Unmarshal(educationJSON, &profile.Educations)
		if err != nil {
			return nil, fmt.Errorf("failed to parse education JSON: %w", err)
		}
	}
	//handling availability
	if err := json.Unmarshal(availabilityRaw, &profile.Availability.Availability); err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *UserRepository) UpdateInstructorStatus(ctx context.Context, profileID uuid.UUID) error {
	query, args, err := sq.Update("instructor_profile ip").
		Set("is_verified", "true").
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"ip.ID": profileID}).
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

func (r *UserRepository) GetVerificationFromProfileID(ctx context.Context, profileID uuid.UUID) (*domain.Verification, error) {
	var emailVerified, phoneVerified sql.NullBool

	query, args, err := sq.
		Select("email_verified", "phone_number_verified").
		From("profile p").
		LeftJoin("INSTRUCTOR_PROFILE IP ON IP.PROFILE_ID = P.ID").
		Where(sq.Eq{"ip.id": profileID}).
		Where("p.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(&emailVerified, &phoneVerified)
	if err != nil {
		return nil, fmt.Errorf("failed to scan verification for profile %s: %w", profileID, err)
	}

	verification := domain.Verification{}
	if emailVerified.Valid {
		verification.EmailVerified = emailVerified.Bool
	}
	if phoneVerified.Valid {
		verification.PhoneNumberVerified = phoneVerified.Bool
	}

	return &verification, nil
}
func (r *UserRepository) IsEmailVerified(ctx context.Context, userID uuid.UUID) (bool, error) {
	var emailVerified sql.NullBool

	query, args, err := sq.
		Select("email_verified").
		From("profile p").
		Where(sq.Eq{"p.user_id": userID}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return false, fmt.Errorf("failed to build query: %w", err)
	}

	if err := r.DB.QueryRow(ctx, query, args...).Scan(&emailVerified); err != nil {
		return false, fmt.Errorf("failed to query email verification for user %s: %w", userID, err)
	}

	if !emailVerified.Valid {
		return false, nil
	}

	return emailVerified.Bool, nil
}

func (r *UserRepository) GetUserById(ctx context.Context, userId uuid.UUID) (*domain.User, error) {

	var user domain.User

	query, args, err := sq.
		Select("U.ID", "U.USERNAME", "U.PASSWORD", "U.ROLE_ID", "ROLE.ROLE_TYPE").
		From("users u").
		Join("role ON u.role_id = role.id").
		Where(sq.Eq{"id": userId}).
		Where("u.deleted_at IS NULL").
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

func (r *UserRepository) UpdateInstructorAbouts(ctx context.Context, userId uuid.UUID, abouts *domain.InstructorAboutUpdate) error {
	Bio := nullString(abouts.Bio)
	Linkedin := nullString(abouts.Linkedin)

	query, args, err := sq.Update("profile p").
		Set("bio", sq.Expr("COALESCE(?, bio)", Bio)).
		Set("linkedin", sq.Expr("COALESCE(?, linkedin)", Linkedin)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"p.user_id": userId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query for instructor abouts: %w", err)
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query for instructor abouts: %w", err)
	}
	return nil
}

func (r *UserRepository) UpdateInstructorSkills(ctx context.Context, instructorProfileId uuid.UUID, abouts *domain.InstructorAboutUpdate) error {
	audienceLevelsJSON, err := json.Marshal(abouts.AudienceLevels)
	if err != nil {
		return err
	}

	teachingMethodsJSON, err := json.Marshal(abouts.TeachingMethods)
	if err != nil {
		return err
	}

	TeachingExperience := nullString(abouts.TeachingExperience)
	EmploymentStatus := nullString(abouts.EmploymentStatus)

	query, args, err := sq.Update("instructor_profile ip").
		Set("years_of_experience", sq.Expr("COALESCE(?, years_of_experience)", TeachingExperience)).
		Set("employment_status", sq.Expr("COALESCE(?, employment_status)", EmploymentStatus)).
		Set("teaching_method", sq.Expr("COALESCE(?, teaching_method)", teachingMethodsJSON)).
		Set("preferred_audience_level", sq.Expr("COALESCE(?, preferred_audience_level)", audienceLevelsJSON)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"ip.id": instructorProfileId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query for instructor skills: %w", err)
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query for instructor skills: %w", err)
	}
	return nil
}

func (r *UserRepository) UpdateInstructorCertificate(ctx context.Context, instructorProfileId uuid.UUID, certificate *domain.Certificate) error {
	SubjectName := nullString(certificate.Subject)
	CertificateName := nullString(certificate.CertificateName)
	Description := nullString(certificate.Description)
	IssuedBy := nullString(certificate.IssuedBy)
	PdfUrl := nullString(certificate.CertificateFileUrl)

	query, args, err := sq.Update("certification c").
		Set("subject_name", sq.Expr("COALESCE(?, subject_name)", SubjectName)).
		Set("certificate_name", sq.Expr("COALESCE(?, certificate_name)", CertificateName)).
		Set("description", sq.Expr("COALESCE(?, description)", Description)).
		Set("issued_by", sq.Expr("COALESCE(?, issued_by)", IssuedBy)).
		Set("from_year", sq.Expr("COALESCE(?, from_year)", certificate.FromYear)).
		Set("to_year", sq.Expr("COALESCE(?, to_year)", certificate.ToYear)).
		Set("pdf_url", sq.Expr("COALESCE(?, pdf_url)", PdfUrl)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"c.id": certificate.Id}).
		Where(sq.Eq{"c.instructor_profile_id": instructorProfileId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query for updating certifications: %w", err)
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query for updating certifications: %w", err)
	}
	return nil
}

func (r *UserRepository) DeleteInstructorCertificate(ctx context.Context, instructorProfileId uuid.UUID, certificateId uuid.UUID) error {
	query, args, err := sq.Update("certification c").
		Set("deleted_at", sq.Expr("NOW()")).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"c.id": certificateId}).
		Where(sq.Eq{"c.instructor_profile_id": instructorProfileId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query for delete instructor Certificate: %w", err)
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query for delete instructor Certificate: %w", err)
	}
	return nil
}

func (r *UserRepository) UpdateInstructorEducation(ctx context.Context, instructorProfileId uuid.UUID, education *domain.Education) error {
	University := nullString(education.University)
	Degree := nullString(education.Degree)
	Specialization := nullString(education.Specialization)
	DegreeCertificateUrl := nullString(education.DegreeCertificateUrl)

	query, args, err := sq.Update("education e").
		Set("university", sq.Expr("COALESCE(?, university)", University)).
		Set("degree", sq.Expr("COALESCE(?, degree)", Degree)).
		Set("specialization", sq.Expr("COALESCE(?, specialization)", Specialization)).
		Set("from_year", sq.Expr("COALESCE(?, from_year)", education.FromYear)).
		Set("to_year", sq.Expr("COALESCE(?, to_year)", education.ToYear)).
		Set("pdf_url", sq.Expr("COALESCE(?, pdf_url)", DegreeCertificateUrl)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"e.id": education.Id}).
		Where(sq.Eq{"e.instructor_profile_id": instructorProfileId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query for updating educations: %w", err)
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query for updating educations: %w", err)
	}
	return nil
}

func (r *UserRepository) DeleteInstructorEducation(ctx context.Context, instructorProfileId uuid.UUID, educationId uuid.UUID) error {
	query, args, err := sq.Update("education e").
		Set("deleted_at", sq.Expr("NOW()")).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"e.id": educationId}).
		Where(sq.Eq{"e.instructor_profile_id": instructorProfileId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query for delete instructor Education: %w", err)
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query for delete instructor Education: %w", err)
	}
	return nil
}

func (r *UserRepository) DeleteInstructorLanguage(ctx context.Context, instructorProfileId uuid.UUID, languageId uuid.UUID) error {
	query, args, err := sq.Update("instructor_languages il").
		Set("deleted_at", sq.Expr("NOW()")).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"il.instructor_profile_id": instructorProfileId}).
		Where(sq.Eq{"il.language_id": languageId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query for delete instructor language: %w", err)
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query for delete instructor language: %w", err)
	}
	return nil
}

func (r *UserRepository) DeleteInstructorCourseCategories(ctx context.Context, instructorProfileId uuid.UUID, categoryId uuid.UUID) error {
	query, args, err := sq.Update("instructor_course_categories icc").
		Set("deleted_at", sq.Expr("NOW()")).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"icc.instructor_profile_id": instructorProfileId}).
		Where(sq.Eq{"icc.course_category_id": categoryId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query for delete instructor course category: %w", err)
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query for delete instructor course category: %w", err)
	}
	return nil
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

func (r *UserRepository) UpdateBasicInstructorInfo(ctx context.Context, profileId uuid.UUID, basicInfo *domain.InstructorBasicInfo) error {
	profilePic := nullString(basicInfo.ProfilePic)
	firstName := nullString(basicInfo.FirstName)
	middleName := nullString(basicInfo.MiddleName)
	lastName := nullString(basicInfo.LastName)
	phoneNumber := nullString(basicInfo.PhoneNumber)
	dateOfBirth := nullString(basicInfo.DateOfBirth)
	address := nullString(basicInfo.Address)
	country := nullString(basicInfo.Country)

	query, args, err := sq.Update("profile p").
		Set("profile_pic", sq.Expr("COALESCE(?, profile_pic)", profilePic)).
		Set("firstname", sq.Expr("COALESCE(?, firstname)", firstName)).
		Set("middlename", sq.Expr("COALESCE(?, middlename)", middleName)).
		Set("lastname", sq.Expr("COALESCE(?, lastname)", lastName)).
		Set("phonenumber", sq.Expr("COALESCE(?, phonenumber)", phoneNumber)).
		Set("date_of_birth", sq.Expr("COALESCE(?, date_of_birth)", dateOfBirth)).
		Set("address", sq.Expr("COALESCE(?, address)", address)).
		Set("country", sq.Expr("COALESCE(?, country)", country)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"p.id": profileId}).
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
func (r *UserRepository) VerifyPhoneByOtp(ctx context.Context, otp string) error {
	query, args, err := sq.
		Update("profile").
		Set("phone_number_verified", true).
		From("otp").
		Where(sq.And{
			sq.Expr("profile.id = otp.customer_profile_id"),
			sq.Eq{"otp.otp": otp},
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

func (r *UserRepository) VerifyEmailByToken(ctx context.Context, token string) error {
	query, args, err := sq.
		Update("profile").
		Set("email_verified", true).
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
func (r *UserRepository) IsOTPValidForSessionBooking(ctx context.Context, otp domain.OTP) (bool, error) {
	query, args, err := sq.
		Select("1").
		From("otp").
		Where(
			sq.And{
				sq.Eq{"otp": otp.Otp},
				sq.Eq{"phone_number": otp.PhoneNumber},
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
func (r *UserRepository) IsOTPValid(ctx context.Context, otp string) (bool, error) {
	query, args, err := sq.
		Select("1").
		From("otp").
		Where(
			sq.And{
				sq.Eq{"otp": otp},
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

	var estudent, published, draft sql.NullInt64
	var rating sql.NullFloat64
	query := sq.
		Select(
			"COALESCE(SUM(C.ENROLLED_STUDENT), 0) AS total_enrolled",
			"COUNT(*) FILTER (WHERE C.STATUS = 'published') AS published_courses",
			"COUNT(*) FILTER (WHERE C.STATUS = 'draft') AS draft_courses",
			"COALESCE(IP.INSTRUCTOR_RATING, 0) AS instructor_rating",
		).
		From("PROFILE P").
		LeftJoin("COURSES C ON C.CREATED_BY = P.USER_ID").
		LeftJoin("INSTRUCTOR_PROFILE IP ON IP.PROFILE_ID = P.ID").
		Where(sq.Eq{"C.CREATED_BY": instructorID}).
		GroupBy("IP.INSTRUCTOR_RATING").
		PlaceholderFormat(sq.Dollar)

	var stats domain.InstructorStats
	sqlStr, args, err := query.ToSql()

	if err != nil {
		return nil, err

	}

	err = r.DB.QueryRow(ctx, sqlStr, args...).Scan(
		&estudent,
		&published,
		&draft,
		&rating,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {

			return &domain.InstructorStats{
				TotalEnrolled:    0,
				PublishedCourses: 0,
				DraftCourses:     0,
				InstructorRating: 0,
			}, nil
		}
		return nil, err
	}

	if estudent.Valid {
		stats.TotalEnrolled = int(estudent.Int64)
	}
	if published.Valid {
		stats.PublishedCourses = int(published.Int64)
	}
	if draft.Valid {
		stats.DraftCourses = int(draft.Int64)
	}
	if rating.Valid {
		stats.InstructorRating = rating.Float64
	}

	return &stats, nil
}
func (r *UserRepository) GetAllUsers(ctx context.Context, page, size uint64, searchTerm, roleType string) ([]*domain.UserList, int, error) {
	query := sq.
		Select(
			"P.ID",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.EMAIL",
			"R.ROLE_TYPE",
			"P.STATUS",
			"P.CREATED_AT",
			"COUNT(*) OVER() AS total_count",
		).
		From("PROFILE P").
		LeftJoin("USERS U ON U.ID = P.USER_ID").
		LeftJoin("ROLE R ON R.ID = U.ROLE_ID").
		Where("P.DELETED_AT IS NULL").
		OrderBy("P.CREATED_AT DESC").
		Limit(size).
		Offset((page - 1) * size)

	// --- Filter by role type ---
	if roleType != "" {
		query = query.Where(sq.Expr("R.ROLE_TYPE = ?", roleType))
	}

	// --- Search by name or role using Soundex + Trigrams ---
	if searchTerm != "" {
		ilikePattern := "%" + searchTerm + "%"
		safeTerm := strings.ReplaceAll(searchTerm, "'", "''")

		query = query.Where(
			sq.Or{

				sq.Expr("P.FIRSTNAME ILIKE ?", ilikePattern),
				sq.Expr("P.LASTNAME ILIKE ?", ilikePattern),
				sq.Expr("TRIM(COALESCE(P.FIRSTNAME, '') || ' ' || COALESCE(P.LASTNAME, '')) ILIKE ?", ilikePattern),

				// SOUNDEX similarity
				sq.Expr(fmt.Sprintf("SOUNDEX(P.FIRSTNAME) = SOUNDEX('%s')", safeTerm)),
				sq.Expr(fmt.Sprintf("SOUNDEX(P.LASTNAME) = SOUNDEX('%s')", safeTerm)),

				// Trigram similarity
				sq.Expr(fmt.Sprintf("SIMILARITY(P.FIRSTNAME, '%s') > 0.3", safeTerm)),
				sq.Expr(fmt.Sprintf("SIMILARITY(P.LASTNAME, '%s') > 0.3", safeTerm)),
			},
		)
	}

	sqlStr, args, err := query.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.DB.Query(ctx, sqlStr, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var total int
	var users []*domain.UserList

	for rows.Next() {
		var u domain.UserList
		err := rows.Scan(
			&u.ID,
			&u.FirstName,
			&u.LastName,
			&u.Email,
			&u.Role,
			&u.Status,
			&u.Joined,
			&total,
		)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, &u)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *UserRepository) GetUsersDetailsFromID(ctx context.Context, id uuid.UUID) (*domain.UserList, error) {

	sqlStr, args, err := sq.
		Select(
			"P.ID",
			"FIRSTNAME",
			"LASTNAME",
			"EMAIL",
			"R.ROLE_TYPE",
			"P.STATUS",
			"P.CREATED_AT").
		From("PROFILE P").
		LeftJoin("USERS U ON U.ID = P.USER_ID").
		LeftJoin("ROLE R ON R.ID = U.ROLE_ID").
		Where("P.DELETED_AT IS NULL").
		Where(sq.Eq{"p.id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	var p domain.UserList
	err = r.DB.QueryRow(ctx, sqlStr, args...).Scan(&p.ID,
		&p.FirstName,
		&p.LastName,
		&p.Email,
		&p.Role,
		&p.Status,
		&p.Joined)
	if err != nil {
		return nil, err
	}

	return &p, err

}
func (r *UserRepository) GetUserStatsForAdmin(ctx context.Context) (*domain.AdminStats, error) {
	query, args, err := sq.Select(
		"COUNT(*) AS TOTAL_USERS",
		"COUNT(*) FILTER (WHERE R.ROLE_TYPE IN ('ROLE_SUPPORT', 'ROLE_CUSTOMERCARE', 'ROLE_ADMIN')) AS ADMIN_STAFF",
		"COUNT(*) FILTER (WHERE R.ROLE_TYPE IN ('ROLE_STUDENT', 'ROLE_INSTRUCTOR')) AS PLATFORM_USERS",
		"COUNT(*) FILTER (WHERE P.STATUS = 'active') AS ACTIVE_PROFILES",
	).
		From("	USERS U").
		LeftJoin("ROLE R ON R.ID = U.ROLE_ID").
		LeftJoin("PROFILE P ON P.USER_ID = U.ID").
		Where("U.DELETED_AT IS NULL").
		Where("p.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var stats domain.AdminStats

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&stats.TotalUsers,
		&stats.AdminStaff,
		&stats.PlatformUsers,
		&stats.ActiveUsers)
	if err != nil {
		return nil, err
	}
	return &stats, nil
}
func (r *UserRepository) GetInstructorsForAdminPaginated(
	ctx context.Context,
	searchTerm string,
	page, size uint64,
) ([]*domain.AdminInstructorList, int, error) {

	offset := (page - 1) * size

	// Base query
	query := sq.
		Select(
			"IP.ID",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.EMAIL",
			"IP.CREATED_AT",
			"IP.IS_VERIFIED",
			"COUNT(*) OVER() AS TOTAL_COUNT",
		).
		From("INSTRUCTOR_PROFILE IP").
		LeftJoin("PROFILE P ON P.ID = IP.PROFILE_ID AND P.DELETED_AT IS NULL").
		Where(sq.Eq{"IP.DELETED_AT": nil}).
		OrderBy("IP.CREATED_AT DESC").
		Limit(size).
		Offset(offset).
		PlaceholderFormat(sq.Dollar)

	if searchTerm != "" {
		searchPattern := "%" + searchTerm + "%"
		query = query.Where(
			sq.Or{
				sq.Expr("P.FIRSTNAME ILIKE ?", searchPattern),
				sq.Expr("P.LASTNAME ILIKE ?", searchPattern),
			},
		)
	}

	query = query.Where(
		sq.Expr(`
			EXISTS (SELECT 1 FROM INSTRUCTOR_LANGUAGES IL WHERE IL.INSTRUCTOR_PROFILE_ID = IP.ID)
			AND EXISTS (SELECT 1 FROM EDUCATION E WHERE E.INSTRUCTOR_PROFILE_ID = IP.ID)
			AND EXISTS (SELECT 1 FROM INSTRUCTOR_COURSE_CATEGORIES ICC WHERE ICC.INSTRUCTOR_PROFILE_ID = IP.ID)
		`),
	)

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.DB.Query(ctx, sqlStr, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var instructors []*domain.AdminInstructorList
	var totalCount int

	for rows.Next() {
		var i domain.AdminInstructorList
		var total sql.NullInt64

		err = rows.Scan(
			&i.ID,
			&i.FirstName,
			&i.LastName,
			&i.Email,
			&i.Submitted,
			&i.IsVerifed,
			&total,
		)
		if err != nil {
			return nil, 0, err
		}

		instructors = append(instructors, &i)
		totalCount = int(total.Int64)
	}

	return instructors, totalCount, nil
}

func (r *UserRepository) GetInstructorListForAdmin(ctx context.Context) ([]*domain.AdminInstructorList, error) {

	sqlStr, args, err := sq.
		Select(
			"IP.ID",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.EMAIL",
			"ARRAY_AGG(DISTINCT CC.NAME)",
			"IP.CREATED_AT",
			"IP.IS_VERIFIED").
		From("INSTRUCTOR_PROFILE IP").
		LeftJoin("PROFILE P ON P.ID = IP.PROFILE_ID AND P.DELETED_AT IS NULL").
		LeftJoin("INSTRUCTOR_COURSE_CATEGORIES ICC ON ICC.INSTRUCTOR_PROFILE_ID = IP.ID").
		LeftJoin("COURSE_CATEGORY CC ON CC.ID = ICC.COURSE_CATEGORY_ID").
		Where("IP.deleted_at IS NULL").
		GroupBy("IP.ID,P.FIRSTNAME,P.LASTNAME,P.EMAIL,IP.CREATED_AT,IP.IS_VERIFIED").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	rows, err := r.DB.Query(ctx, sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []*domain.AdminInstructorList
	for rows.Next() {

		var p domain.AdminInstructorList
		err = rows.Scan(&p.ID,
			&p.FirstName,
			&p.LastName,
			&p.Email,
			&p.CourseCategories,
			&p.Submitted,
			&p.IsVerifed)
		profiles = append(profiles, &p)
		if err != nil {
			return nil, err
		}
	}
	return profiles, err

}

func (r *UserRepository) GetStudentListForInstructor(ctx context.Context, instructorID uuid.UUID) ([]*domain.InstructorStudentList, error) {
	var profilePic sql.NullString
	sqlStr, args, err := sq.
		Select(
			"U.ID",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.EMAIL",
			"P.PROFILE_PIC",
			"ARRAY_AGG(DISTINCT C.TITLE)",
		).
		From("PROFILE P").
		LeftJoin("USERS U ON U.ID = P.USER_ID AND P.DELETED_AT IS NULL").
		LeftJoin("ENROLLMENTS E ON E.USER_ID = U.ID").
		LeftJoin("COURSES C ON C.ID = E.COURSE_ID").
		Where(sq.Eq{"C.CREATED_BY": instructorID}).
		Where("p.deleted_at IS NULL").
		GroupBy("U.ID,P.FIRSTNAME,P.LASTNAME,P.EMAIL,P.PROFILE_PIC").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	rows, err := r.DB.Query(ctx, sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []*domain.InstructorStudentList
	for rows.Next() {

		var p domain.InstructorStudentList
		err = rows.Scan(&p.ID,
			&p.FirstName,
			&p.LastName,
			&p.Email,
			&profilePic,
			&p.Courses)
		if profilePic.Valid {
			p.ProfilePic = profilePic.String
		}
		students = append(students, &p)
		if err != nil {
			return nil, err
		}
	}
	return students, err
}

func (r *UserRepository) GetStudentsGroupedInCourses(ctx context.Context, instructorID uuid.UUID) ([]*domain.InstructorCourseListWithStudent, error) {
	query := `
	SELECT
		C.TITLE AS course_title,
		JSON_AGG(
			JSON_BUILD_OBJECT(
				'first_name', P.FIRSTNAME,
				'last_name', P.LASTNAME,
				'profile_pic', P.PROFILE_PIC,
				'progress', COALESCE(UCP.PROGRESS_PERCENTAGE, 0)
			)
		) AS students
	FROM
		COURSES C
		INNER JOIN ENROLLMENTS E ON E.COURSE_ID = C.ID
		LEFT JOIN USERS U ON U.ID = E.USER_ID
		LEFT JOIN PROFILE P ON P.USER_ID = U.ID
		LEFT JOIN USER_COURSE_PROGRESS UCP ON UCP.USER_ID = U.ID AND UCP.COURSE_ID = C.ID
	WHERE
		C.CREATED_BY = $1
		AND p.deleted_at IS NULL
	GROUP BY
		C.ID, C.TITLE;
	`

	rows, err := r.DB.Query(ctx, query, instructorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*domain.InstructorCourseListWithStudent

	for rows.Next() {
		var course domain.InstructorCourseListWithStudent
		var studentsJSON []byte

		err := rows.Scan(&course.Title, &studentsJSON)
		if err != nil {
			return nil, err
		}

		// Decode JSON_AGG result into slice of students
		err = json.Unmarshal(studentsJSON, &course.Students)
		if err != nil {
			return nil, err
		}

		result = append(result, &course)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
func (r *UserRepository) GetCountOfUnverifiedInstructorProfile(ctx context.Context) (int, error) {
	query, args, err := sq.
		Select("COUNT(*)").
		From("INSTRUCTOR_PROFILE ip").
		Where(sq.Eq{"IS_VERIFIED": false}).
		Where("DELETED_AT IS NULL").Where(
		sq.Expr(`
			EXISTS (SELECT 1 FROM INSTRUCTOR_LANGUAGES IL WHERE IL.INSTRUCTOR_PROFILE_ID = IP.ID)
			AND EXISTS (SELECT 1 FROM EDUCATION E WHERE E.INSTRUCTOR_PROFILE_ID = IP.ID)
			AND EXISTS (SELECT 1 FROM INSTRUCTOR_COURSE_CATEGORIES ICC WHERE ICC.INSTRUCTOR_PROFILE_ID = IP.ID)
		`),
	).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return 0, err
	}

	var count int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
