package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

//go:generate mockgen -source=user.go -destination=mock/user.go -package=mock

type UserRepository interface {
	GetUserByUserID(ctx context.Context, UserId uuid.UUID) (*domain.User, error)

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
	InsertInstructorVideoUrl(ctx context.Context, video_url string, upload_id string, profileId uuid.UUID) (uuid.UUID, error)

	//GetRoleIDByRoleType gets the RoleID according to the RoleType
	GetRoleIDByRoleType(ctx context.Context, roleType string) (uuid.UUID, error)

	//Inserts the profile into the database
	CreateUser(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error)

	//Creates profile after user is created
	CreateProfile(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error)

	//To get complete instructor profile (for editing, form filling, progress tracking etc)
	GetCompleteInstructorProfileByUserId(ctx context.Context, userId uuid.UUID) (*domain.InstructorProfileAggregate, error)

	UpdateProfile(ctx context.Context, profile *domain.Profile) error
	UpdatePassword(ctx context.Context, Newpass string, courseID uuid.UUID) error
	UpdateBasicInstructorInfo(ctx context.Context, profileId uuid.UUID, basicInfo *domain.InstructorBasicInfo) error

	// Updates the Instructor abouts (bio and linked in)
	UpdateInstructorAbouts(ctx context.Context, userId uuid.UUID, abouts *domain.InstructorAboutUpdate) error

	// Updates the Instructor skills
	UpdateInstructorSkills(ctx context.Context, instructorProfileId uuid.UUID, abouts *domain.InstructorAboutUpdate) error

	//This delete the instructor languages
	DeleteInstructorLanguage(ctx context.Context, instructorProfileId uuid.UUID, languageId uuid.UUID) error

	//This deletes the instructor course category
	DeleteInstructorCourseCategories(ctx context.Context, instructorProfileId uuid.UUID, categoryId uuid.UUID) error

	// This updates the instructor certificate
	UpdateInstructorCertificate(ctx context.Context, instructorProfileId uuid.UUID, certificate *domain.Certificate) error

	// This deletes the instructor certificate
	DeleteInstructorCertificate(ctx context.Context, instructorProfileId uuid.UUID, certificateId uuid.UUID) error

	// This updates the instructor education
	UpdateInstructorEducation(ctx context.Context, instructorProfileId uuid.UUID, education *domain.Education) error

	// This deletes the instructor education
	DeleteInstructorEducation(ctx context.Context, instructorProfileId uuid.UUID, educationId uuid.UUID) error

	GetUserById(ctx context.Context, userId uuid.UUID) (*domain.User, error)

	GetEmailFromUserID(ctx context.Context, id uuid.UUID) (string, error)
	GetEmailFromProfileID(ctx context.Context, id uuid.UUID) (string, error)
	DeleteExistingOTP(ctx context.Context, customerProfileID uuid.UUID, phoneNumber string) error
	CreateOTP(ctx context.Context, otp *domain.OTP) (*domain.OTP, error)
	UseOTP(ctx context.Context, token string) error
	GetOTP(ctx context.Context, otpCode string) (*domain.OTP, error)
	VerifyEmailByToken(ctx context.Context, token string) error
	IsOTPTokenValid(ctx context.Context, token string) (bool, error)
	GetUnverifiedProfiles(ctx context.Context) ([]domain.Profile, error)
	GetOtpFromProfileID(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
	GetInstructorRevenuefromInstructorProfileId(ctx context.Context, id uuid.UUID) (*float64, error)
	GetUserIdByProfileId(ctx context.Context, id uuid.UUID) (*uuid.UUID, error)
	GetProfileByUserID(ctx context.Context, id *uuid.UUID) (*domain.ProfileWithRole, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) error
	GetInstructorStats(ctx context.Context, instructorID uuid.UUID) (*domain.InstructorStats, error)
	GetAvailibilityFromProfileID(ctx context.Context, profileID uuid.UUID, day string) (*uuid.UUID, error)
	IsAvailable(ctx context.Context, profileID uuid.UUID, day string) (bool, error)
	InsertInstructorAvailability(ctx context.Context, availability *domain.InstructorAvailability, profileId uuid.UUID) (*domain.InstructorAvailability, error)
	UpdateInstructorAvailability(ctx context.Context, availability *domain.InstructorAvaiabilityWithProfileID) (*domain.InstructorAvaiabilityWithProfileID, error)
	GetInstructorAvailability(ctx context.Context, tutorID uuid.UUID) ([]*domain.InstructorAvaiabilityWithProfileID, error)
	DeleteInstructorAvailability(ctx context.Context, ID uuid.UUID) error
	UpdateInsertInstructorAvailability(ctx context.Context, availability *domain.InstructorAvaiabilityWithProfileID) (*domain.InstructorAvaiabilityWithProfileID, error)
	GetUserStatsForAdmin(ctx context.Context) (*domain.AdminStats, error)
	GetInstructorListForAdmin(ctx context.Context) ([]*domain.AdminInstructorList, error)
	GetUsersDetailsFromID(ctx context.Context, id uuid.UUID) (*domain.UserList, error)
	UpdateInstructorStatus(ctx context.Context, profileID uuid.UUID) error
	GetInstructorDetailsByInstructorProfileId(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfileAggregate, error)
	GetVerificationFromProfileID(ctx context.Context, profileID uuid.UUID) (*domain.Verification, error)
	GetStudentListForInstructor(ctx context.Context, instructorID uuid.UUID) ([]*domain.InstructorStudentList, error)
	GetStudentsGroupedInCourses(ctx context.Context, instructorID uuid.UUID) ([]*domain.InstructorCourseListWithStudent, error)
	CreateEmptyInstructorProfile(ctx context.Context, profile_id uuid.UUID) error
	DeleteInstructorAvailabilityByDay(ctx context.Context, day string) error
	GetBasicProfileByUserID(ctx context.Context, id *uuid.UUID) (*domain.ProfileWithRole, error)
	GetUserIDFromInstructorProfileID(ctx context.Context, id *uuid.UUID) (uuid.UUID, error)
	GetOtpCodeForMobileFromProfileID(ctx context.Context, id uuid.UUID) (*string, error)
	VerifyPhoneByOtp(ctx context.Context, otp string) error
	UsePhoneOTP(ctx context.Context, token string) error
	IsEmailVerified(ctx context.Context, userID uuid.UUID) (bool, error)
	GetInstructorProfileIDFromCourseID(ctx context.Context, courseID uuid.UUID) (uuid.UUID, error)
	UpdateInstructorRating(ctx context.Context, rating *domain.AvgInstructorRating) error
	UpdateRating(ctx context.Context, rating *domain.AvgSessionInstructorRating) error
	//GetAllUsers(ctx context.Context, page, size uint64, searchTerm, roleType string) ([]*domain.UserList, error)
	GetInstructorsForAdminPaginated(ctx context.Context, searchTerm string, page, size uint64) ([]*domain.AdminInstructorList, int, error)
	IsInstructorVideoAvailable(ctx context.Context, id uuid.UUID) (bool, error)
	CreateNewInstructorIntro(ctx context.Context, video_url string, upload_id string, profile_id uuid.UUID) (uuid.UUID, error)
	InsertInstructorIntroVideoId(ctx context.Context, video_id uuid.UUID, profileId uuid.UUID) error
	UpdateMuxData(ctx context.Context, video *domain.IntroVideo) (*domain.IntroVideo, error)
	GetCountOfUnverifiedInstructorProfile(ctx context.Context) (int, error)
	IsOTPValid(ctx context.Context, otp string) (bool, error)
	IsOTPValidForSessionBooking(ctx context.Context, otp domain.OTP) (bool, error)
	UpdateInstructorPricing(ctx context.Context, pricing *domain.Pricing, profileId uuid.UUID) error
	CheckIfPricingExists(ctx context.Context, profileId uuid.UUID) bool
	GetInstructorPricing(ctx context.Context, profileId uuid.UUID) (*domain.Pricing, error)
	GetAllUsers(ctx context.Context, page, size uint64, searchTerm, roleType string) ([]*domain.UserList, int, error)
}

type UserService interface {

	// Register registers a new user
	Register(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error)

	//Insert instructor bio
	InsertInstructorBio(ctx context.Context, instructor *domain.InstructorBioAggregate, user_id uuid.UUID) (*domain.InstructorBioAggregate, error)

	//Inserts instructor's certificaitons
	InsertInstructorCertifications(ctx context.Context, certifications []domain.Certificate, user_id uuid.UUID, deleted_certificate_ids []uuid.UUID) ([]domain.Certificate, error)

	//Inserts instructor's educations
	InsertInstructorEducations(ctx context.Context, educations []domain.Education, user_id uuid.UUID, deleted_education_ids []uuid.UUID) ([]domain.Education, error)

	//Inserts instructor's pricing
	InsertInstructorPricing(ctx context.Context, pricing *domain.Pricing, user_id uuid.UUID) (*domain.Pricing, error)

	//Inserts instructor's video_url
	InsertInstructorVideoUrl(ctx context.Context, video_url string, upload_id string, user_id uuid.UUID) (*string, error)

	//Inserts instructor availability data

	//Updates the profile
	UpdateProfile(ctx context.Context, profile *domain.Profile) error

	// Updates the basic instructor profile (first step in editing)
	UpdateBasicInstructorInfo(ctx context.Context, userId uuid.UUID, basicInfo *domain.InstructorBasicInfo) error

	// Fetches the complete instructor profile for populating edit fields, progress tracking etc.
	GetCompleteInstructorProfile(ctx context.Context, userId uuid.UUID) (*domain.InstructorProfileAggregate, error)

	UpdatePassword(ctx context.Context, oldpass string, newPass string, us uuid.UUID) error

	//To update instructor's about and skills
	UpdateInstructorAboutsAndSkills(ctx context.Context, userId uuid.UUID, abouts *domain.InstructorAboutUpdate) error

	// To update the instructor's certification
	UpdateInstructorCertificate(ctx context.Context, userId uuid.UUID, certificaitonData *domain.InstructorCertificationUpdate) error

	// To update the instructor's education
	UpdateInstructorEducation(ctx context.Context, userId uuid.UUID, educationData *domain.InstructorEducationUpdate) error

	//To update the complete instructor profile (save all feature)
	UpdateCompleteInstructorProfile(ctx context.Context, userId uuid.UUID, completeProfileData *domain.CompleteInstructorProfileUpdate) error

	//To access the profile progress of the instructor
	GetInstructorProfileProgress(ctx context.Context, userId uuid.UUID) (*domain.InstructorProfileProgress, error)

	//GetInstructorNameOfPublishedCourse(ctx context.Context) ([]string, error)
	GetEmailFromUserID(ctx context.Context, id uuid.UUID) (string, error)
	CreateOTP(ctx context.Context, otp *domain.OTP) (*domain.OTP, error)
	UseOTP(ctx context.Context, token string) error
	GetOTP(ctx context.Context, otpCode string) (*domain.OTP, error)
	VerifyEmailByToken(ctx context.Context, token string) error
	GetUnverifiedProfiles(ctx context.Context) ([]domain.Profile, error)
	GetOtpFromProfileID(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
	GetUserIdByProfileId(ctx context.Context, id uuid.UUID) (*uuid.UUID, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) error
	GetProfile(ctx context.Context, userID *uuid.UUID) (*domain.ProfileWithRole, error)
	GetInstructorStats(ctx context.Context, instructorID uuid.UUID) (*domain.InstructorStats, error)
	InsertInstructorAvailability(ctx context.Context, availabilities []domain.InstructorAvailability, userID uuid.UUID, removedDays []string) ([]domain.InstructorAvailability, error)
	GetInstructorAvailability(ctx context.Context, tutorID uuid.UUID) ([]*domain.InstructorAvaiabilityWithProfileID, error)
	DeleteInstructorAvailability(ctx context.Context, ID uuid.UUID) error
	GetUserStatsForAdmin(ctx context.Context) (*domain.AdminStats, error)
	GetUsersDetailsFromID(ctx context.Context, id uuid.UUID) (*domain.UserList, error)
	GetInstructorListForAdmin(ctx context.Context) ([]*domain.AdminInstructorList, error)
	UpdateInstructorStatus(ctx context.Context, profileID uuid.UUID) error
	GetInstructorDetailsByAdminFromProfileId(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfileAggregate, error)
	UpdateInstructorAvailability(ctx context.Context, availability *domain.InstructorAvaiabilityWithProfileID) (*domain.InstructorAvaiabilityWithProfileID, error)
	// Provides the list of students for instructor
	GetStudentListForInstructor(ctx context.Context, instructorID uuid.UUID) ([]*domain.InstructorStudentList, error)
	//Ths provides list of course with students in it
	GetStudentsGroupedInCourses(ctx context.Context, instructorID uuid.UUID) ([]*domain.InstructorCourseListWithStudent, error)
	VerifyYourEmail(ctx context.Context, userID uuid.UUID) error
	VerifyPhoneByOtp(ctx context.Context, otp string) error
	CreateOtpForPhone(ctx context.Context, userID uuid.UUID) (*domain.OTP, error)
	RequestToVerifyEmail(ctx context.Context, profileId uuid.UUID) error
	RequestToVerifyPhoneNumber(ctx context.Context, profileId uuid.UUID) error
	IsEmailVerified(ctx context.Context, userID uuid.UUID) (bool, error)
	GetInstructorProfileIDFromCourseID(ctx context.Context, courseID uuid.UUID) (uuid.UUID, error)
	UpdateInstructorOverallRating(ctx context.Context) error
	UpdateSessionInstructorRating(ctx context.Context) error
	GetInstructorsForAdminPaginated(ctx context.Context, searchTerm string, page, size uint64) ([]*domain.AdminInstructorList, int, error)
	GetInstructorProfileIdByUserId(ctx context.Context, id uuid.UUID) (*uuid.UUID, error)
	UpdateMuxData(ctx context.Context, video *domain.IntroVideo) (*domain.IntroVideo, error)
	GetCountOfUnverifiedInstructorProfileAndUnverifiedCourses(ctx context.Context) (*domain.Counts, error)
	CreateOtpForPhoneSessionBooking(ctx context.Context, phoneOtp domain.PhoneOtp) (*domain.OTP, error)
	GetInstructorPricing(ctx context.Context, user_id uuid.UUID) (*domain.Pricing, error)
	VerifyPhoneByOtpForSessionBooking(ctx context.Context, otp domain.OTP) error
	GetAllUsers(ctx context.Context, page, size uint64, searchTerm, roleType string) ([]*domain.UserList, int, error)

	GetEmailFromProfileID(ctx context.Context, id uuid.UUID) (string, error)
}
