package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

//go:generate mockgen -source=user.go -destination=mock/user.go -package=mock

type UserRepository interface {

	//GetUserByUserName selects user by username
	GetUserByUserName(ctx context.Context, email string) (*domain.User, error)

	//Get ProfileId by UserId
	GetProfileIdByUserId(ctx context.Context, id uuid.UUID) (*uuid.UUID, error)

	//Get InstructorProfileId
	GetInstructorProfileIdByUserId(ctx context.Context, id uuid.UUID) (*uuid.UUID, error)

	//Complete Basic Profile
	CompleteBasicProfile(ctx context.Context, instructor *domain.InstructorBioAggregate, profileId *uuid.UUID) (*domain.InstructorBioAggregate, error)

	//Create Instructor Profile
	CreateInstructorProfile(ctx context.Context, instructor *domain.InstructorBioAggregate, profileId *uuid.UUID) (*domain.InstructorBioAggregate, error)

	//Check if language exists
	CheckIfLanguageExists(ctx context.Context, languageId uuid.UUID) bool

	//Check if category exists
	CheckIfCategoryExists(ctx context.Context, catetoryId uuid.UUID) bool

	//Insert instructor language
	InsertInstructorLangauge(ctx context.Context, instructorProfileId uuid.UUID, languageId uuid.UUID) error

	//Insert instructor category
	InsertInstructorCourseCategory(ctx context.Context, instructorProfileId uuid.UUID, categoryId uuid.UUID) error

	//Insert instructor certificates
	InsertInstructorCertification(ctx context.Context, certificate *domain.Certificate, profileId uuid.UUID) (*domain.Certificate, error)

	//Inserts instructor's education
	InsertInstructorEducation(ctx context.Context, education *domain.Education, profileId uuid.UUID) (*domain.Education, error)

	//Inserts instructor's pricing
	InsertInstructorPricing(ctx context.Context, pricing *domain.Pricing, profileId uuid.UUID) (*domain.Pricing, error)

	//Inserts instructor's video_url
	InsertInstructorVideoUrl(ctx context.Context, video_url string, profileId uuid.UUID) (*string, error)

	//Inserts instructor's availability
	InsertInstructorAvailability(ctx context.Context, availability *domain.InstructorAvailability, profileId uuid.UUID) (*domain.InstructorAvailability, error)

	//GetRoleIDByRoleType gets the RoleID according to the RoleType
	GetRoleIDByRoleType(ctx context.Context, roleType string) (uuid.UUID, error)

	//Inserts the profile into the database
	CreateUser(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error)

	//Creates profile after user is created
	CreateProfile(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error)

	UpdateProfile(ctx context.Context, profile *domain.Profile) error
	UpdatePassword(ctx context.Context, Newpass string, courseID uuid.UUID) error

	GetUserById(ctx context.Context, userId uuid.UUID) (*domain.User, error)

	GetEmailFromUserID(ctx context.Context, id uuid.UUID) (string, error)
	CreateOTP(ctx context.Context, otp *domain.OTP) (*domain.OTP, error)
	UseOTP(ctx context.Context, token string) error
	GetOTP(ctx context.Context, otpCode string) (*domain.OTP, error)
	VerifyProfileByToken(ctx context.Context, token string) error
	IsOTPTokenValid(ctx context.Context, token string) (bool, error)
	GetUnverifiedProfiles(ctx context.Context) ([]domain.Profile, error)
	GetOtpFromProfileID(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
	UpdateInstructorRating(ctx context.Context, UserID uuid.UUID) error
	GetUserIdByProfileId(ctx context.Context, id uuid.UUID) (*uuid.UUID, error)
	GetProfileByUserID(ctx context.Context, id *uuid.UUID) (*domain.ProfileWithRole, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) error
	GetInstructorStats(ctx context.Context, instructorID uuid.UUID) (*domain.InstructorStats, error)
}

type UserService interface {

	// Register registers a new user
	Register(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error)

	//Insert instructor bio
	InsertInstructorBio(ctx context.Context, instructor *domain.InstructorBioAggregate, user_id uuid.UUID) (*domain.InstructorBioAggregate, error)

	//Inserts instructor's certificaitons
	InsertInstructorCertifications(ctx context.Context, certifications []domain.Certificate, user_id uuid.UUID) ([]domain.Certificate, error)

	//Inserts instructor's educations
	InsertInstructorEducations(ctx context.Context, educations []domain.Education, user_id uuid.UUID) ([]domain.Education, error)

	//Inserts instructor's pricing
	InsertInstructorPricing(ctx context.Context, pricing *domain.Pricing, user_id uuid.UUID) (*domain.Pricing, error)

	//Inserts instructor's video_url
	InsertInstructorVideoUrl(ctx context.Context, video_url string, user_id uuid.UUID) (*string, error)

	//Inserts instructor availability data
	InsertInstructorAvailability(ctx context.Context, availability *domain.InstructorAvailability, user_id uuid.UUID) (*domain.InstructorAvailability, error)

	//Updates the profile
	UpdateProfile(ctx context.Context, profile *domain.Profile) error

	UpdatePassword(ctx context.Context, oldpass string, newPass string, us uuid.UUID) error

	//GetInstructorNameOfPublishedCourse(ctx context.Context) ([]string, error)
	GetEmailFromUserID(ctx context.Context, id uuid.UUID) (string, error)
	CreateOTP(ctx context.Context, otp *domain.OTP) (*domain.OTP, error)
	UseOTP(ctx context.Context, token string) error
	GetOTP(ctx context.Context, otpCode string) (*domain.OTP, error)
	VerifyProfileByToken(ctx context.Context, token string) error

	GetUnverifiedProfiles(ctx context.Context) ([]domain.Profile, error)
	GetOtpFromProfileID(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
	UpdateInstructorRating(ctx context.Context, CourseID uuid.UUID) error
	GetUserIdByProfileId(ctx context.Context, id uuid.UUID) (*uuid.UUID, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) error

	GetProfile(ctx context.Context, userID *uuid.UUID) (*domain.ProfileWithRole, error)
	GetInstructorStats(ctx context.Context, instructorID uuid.UUID) (*domain.InstructorStats, error)
}
