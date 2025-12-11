package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"time"

	"github.com/google/uuid"

	"github.com/brainztechs/edu-quest/internal/common/utils"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/brainztechs/edu-quest/internal/core/util"
)

type UserService struct {
	repo                           port.UserRepository
	emailService                   port.EmailService
	JobService                     port.JobService
	course                         port.CourseRepository
	awsService                     port.AwsService
	PaymentService                 port.PaymentService
	ProfileProgressTrackingService port.ProfileProgressTrackingService
	notificationService            port.NotificationService
	RatingsRepo                    port.RatingsRepository
}

func NewUserService(repo port.UserRepository,
	es port.EmailService,
	js port.JobService,
	course port.CourseRepository,
	awsService port.AwsService,
	paymentService port.PaymentService,
	profileProgressTrackingService port.ProfileProgressTrackingService,
	notificationSer port.NotificationService,
	ratingRepo port.RatingsRepository) *UserService {
	return &UserService{
		repo:                           repo,
		emailService:                   es,
		JobService:                     js,
		course:                         course,
		awsService:                     awsService,
		PaymentService:                 paymentService,
		ProfileProgressTrackingService: profileProgressTrackingService,
		notificationService:            notificationSer,
		RatingsRepo:                    ratingRepo,
	}
}

func (s *UserService) Register(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error) {
	// Generate IDs and timestamps
	user.User.ID = uuid.New()

	now := time.Now()

	user.User.CreatedAt = now
	user.User.UpdatedAt = now

	user.Profile.ID = uuid.New()

	password, err := util.HashPassword(user.User.Password)
	if err != nil {
		return nil, fmt.Errorf("error hasing password:%w", err)
	}
	user.User.Password = password

	// Fetch role ID
	roleID, err := s.repo.GetRoleIDByRoleType(ctx, user.RoleType)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch role ID: %w", err)
	}

	user.User.RoleId = roleID

	// Insert user
	user, err = s.repo.CreateUser(ctx, user)

	if err != nil {
		return nil, err
	}

	// Insert profile
	user, err = s.repo.CreateProfile(ctx, user)
	if err != nil {
		return nil, err
	}

	go func(s *UserService, u *domain.UserAggregate) {

		ctx := context.Background()

		otp := &domain.OTP{
			CustomerProfileID: u.Profile.ID,
			Token:             uuid.New(),
		}

		_, err := s.CreateOTP(ctx, otp)
		if err != nil {
			fmt.Printf("Error in creating otp : %v\n", err)
			return
		}

		notif := &domain.Notification{
			Title:      "Welcome To Edtech 🎉",
			Channel:    "email",
			EventType:  "user_created",
			Category:   "system",
			Status:     "unread",
			ReceiverID: u.User.ID,
			Receiver: domain.MapType{
				"email": u.User.UserName,
			},
			Metadata: domain.MapType{
				"body": map[string]any{
					"Header":     fmt.Sprintf("Welcome %s 🎉", user.Profile.FirstName),
					"Message":    "We’re excited to have you at EduQuest! Your learning journey starts now.\n To verify click the link below",
					"ButtonURL":  fmt.Sprintf("%s/verification?token=%s&type=email", os.Getenv("URL"), otp.Token.String()),
					"ButtonText": "Verify Your Email",
				},
			},
		}

		if _, err := s.notificationService.CreateNotification(ctx, notif); err != nil {
			log.Println("notification error:", err)
		} else {
			log.Printf("notification created for user %s\n", u.User.UserName)
		}
	}(s, user)
	// Create additional (empty) Instructor Profile if role is instructor
	if user.RoleType == "ROLE_INSTRUCTOR" {
		err = s.repo.CreateEmptyInstructorProfile(ctx, user.Profile.ID)
		if err != nil {
			return nil, err
		}
	}
	return user, nil
}

func (s *UserService) GetProfile(ctx context.Context, userID *uuid.UUID) (*domain.ProfileWithRole, error) {

	// Fetch profile from the repository
	profile, err := s.repo.GetProfileByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if profile.ProfilePic != "" {
		url, err := s.awsService.GetPreSignedURLRead(profile.ProfilePic)
		if err != nil {
			return nil, err
		}
		profile.ProfilePic = url
	}

	return profile, nil

}

func (s *UserService) InsertInstructorBio(ctx context.Context, instructor *domain.InstructorBioAggregate, user_id uuid.UUID) (*domain.InstructorBioAggregate, error) {

	//First get the profile id.
	profile_id, err := s.repo.GetProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}
	// call

	_, err = s.repo.CompleteBasicProfile(ctx, instructor, profile_id)
	if err != nil {
		return nil, errors.New("could not complete basic profile of instructor")
	}

	instructor, err = s.repo.CreateInstructorProfile(ctx, instructor, profile_id)
	if err != nil {
		return nil, errors.New("could not create instructor profile")
	}

	for _, languageId := range instructor.Languages {
		parsedLanguageId, err := uuid.Parse(languageId)
		if err != nil {
			return nil, errors.New("could not parse language id")
		}
		exists := s.repo.CheckIfLanguageExists(ctx, parsedLanguageId)
		if !exists {
			return nil, errors.New("language doesn't exist")
		}

		err = s.repo.InsertInstructorLangauge(ctx, instructor.Id, parsedLanguageId)
		if err != nil {
			return nil, err
		}
	}

	for _, categoryId := range instructor.Categories {
		parsedCategoryId, err := uuid.Parse(categoryId)
		if err != nil {
			return nil, errors.New("could not parse course category id")
		}
		exists := s.repo.CheckIfCategoryExists(ctx, parsedCategoryId)
		if !exists {
			return nil, errors.New("course category doesn't exist")
		}

		err = s.repo.InsertInstructorCourseCategory(ctx, instructor.Id, parsedCategoryId)
		if err != nil {
			return nil, errors.New("could not insert instructor course category")
		}
	}

	// Delete languages of instructor
	for _, languageId := range instructor.DeletedLanguages {
		parsedLanguageId, err := uuid.Parse(languageId)
		if err != nil {
			return nil, fmt.Errorf("could not parse language id %w", err)
		}

		err = s.repo.DeleteInstructorLanguage(ctx, instructor.Id, parsedLanguageId)
		if err != nil {
			return nil, err
		}
	}

	//Delete course categories of instructor
	for _, categoryId := range instructor.DeletedCategories {
		parsedCategoryId, err := uuid.Parse(categoryId)
		if err != nil {
			return nil, fmt.Errorf("could not parse course category id %w", err)
		}

		err = s.repo.DeleteInstructorCourseCategories(ctx, instructor.Id, parsedCategoryId)
		if err != nil {
			return nil, fmt.Errorf("could not delete instructor course category %w", err)
		}
	}

	var profileProgressData domain.InstructorProfileProgress
	profileProgressData.Feature = "about_you"
	profileProgressData.Step = 1
	profileProgressData.ProfileId = *profile_id

	_, err = s.ProfileProgressTrackingService.InsertInstructorProfileProgress(ctx, &profileProgressData)
	if err != nil {
		return nil, errors.New("could not insert profile progress")
	}
	return instructor, nil

}

func (s *UserService) InsertInstructorCertifications(ctx context.Context, certifications []domain.Certificate, user_id uuid.UUID, deleted_certificate_ids []uuid.UUID) ([]domain.Certificate, error) {

	// Get the profile_id
	profile_id, err := s.repo.GetProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	// get the instructor profile id.
	instructorProfileId, err := s.repo.GetInstructorProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, fmt.Errorf("could not get profile id from user id %w", err)
	}

	// seperate new and old certificates
	var newCertificates []domain.Certificate
	var oldCertificates []domain.Certificate

	for _, cert := range certifications {
		if cert.Id == "" {
			newCertificates = append(newCertificates, cert)
		} else {
			oldCertificates = append(oldCertificates, cert)
		}
	}

	// Insert new certificates
	for i := range newCertificates {
		_, err := s.repo.InsertInstructorCertification(ctx, &newCertificates[i], *instructorProfileId)

		if err != nil {
			return nil, fmt.Errorf("failed to insert new certification: %w", err)
		}
	}

	// Update old certificates
	for i := range oldCertificates {
		err := s.repo.UpdateInstructorCertificate(ctx, *instructorProfileId, &oldCertificates[i])
		if err != nil {
			return nil, fmt.Errorf("failed to update old certificate: %w", err)
		}
	}

	// Delete certificates
	for _, certId := range deleted_certificate_ids {

		err = s.repo.DeleteInstructorCertificate(ctx, *instructorProfileId, certId)
		if err != nil {
			return nil, err
		}
	}

	var profileProgressData domain.InstructorProfileProgress
	profileProgressData.Feature = "certifications"
	profileProgressData.Step = 2
	profileProgressData.ProfileId = *profile_id

	_, err = s.ProfileProgressTrackingService.InsertInstructorProfileProgress(ctx, &profileProgressData)
	if err != nil {
		return nil, errors.New("could not insert profile progress")
	}

	return certifications, nil
}

func (s *UserService) InsertInstructorEducations(ctx context.Context, educations []domain.Education, user_id uuid.UUID, deleted_education_ids []uuid.UUID) ([]domain.Education, error) {
	profile_id, err := s.repo.GetProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	//First get the instructor profile id.
	instructorProfileId, err := s.repo.GetInstructorProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, fmt.Errorf("could not get profile id from user id %w", err)
	}

	// seperate new and old certificates
	var newEducations []domain.Education
	var oldEducations []domain.Education

	for _, edu := range educations {
		if edu.Id == "" {
			newEducations = append(newEducations, edu)
		} else {
			oldEducations = append(oldEducations, edu)
		}
	}

	// Insert new education
	for i := range newEducations {
		_, err := s.repo.InsertInstructorEducation(ctx, &newEducations[i], *instructorProfileId)

		if err != nil {
			return nil, fmt.Errorf("failed to insert new education: %w", err)
		}
	}

	// Update old education
	for i := range oldEducations {
		err := s.repo.UpdateInstructorEducation(ctx, *instructorProfileId, &oldEducations[i])
		if err != nil {
			return nil, fmt.Errorf("failed to update old education: %w", err)
		}
	}

	// Delete education
	for _, eduId := range deleted_education_ids {

		err = s.repo.DeleteInstructorEducation(ctx, *instructorProfileId, eduId)
		if err != nil {
			return nil, err
		}
	}

	var profileProgressData domain.InstructorProfileProgress
	profileProgressData.Feature = "educations"
	profileProgressData.Step = 3
	profileProgressData.ProfileId = *profile_id

	_, err = s.ProfileProgressTrackingService.InsertInstructorProfileProgress(ctx, &profileProgressData)
	if err != nil {
		return nil, errors.New("could not insert profile progress")
	}

	return educations, nil
}

func (s *UserService) InsertInstructorPricing(ctx context.Context, pricing *domain.Pricing, user_id uuid.UUID) (*domain.Pricing, error) {
	profile_id, err := s.repo.GetProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	//First get the instructor_profile id.
	instructor_profile_id, err := s.repo.GetInstructorProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	exists := s.repo.CheckIfPricingExists(ctx, *instructor_profile_id)
	if exists {
		err = s.repo.UpdateInstructorPricing(ctx, pricing, *instructor_profile_id)
		if err != nil {
			return nil, err
		}
	} else {
		_, err = s.repo.InsertInstructorPricing(ctx, pricing, *instructor_profile_id)

		if err != nil {
			return nil, fmt.Errorf("failed to insert pricing: %w", err)
		}

		var profileProgressData domain.InstructorProfileProgress
		profileProgressData.Feature = "pricing"
		profileProgressData.Step = 6
		profileProgressData.ProfileId = *profile_id

		_, err = s.ProfileProgressTrackingService.InsertInstructorProfileProgress(ctx, &profileProgressData)
		if err != nil {
			return nil, errors.New("could not insert profile progress")
		}
	}

	return pricing, nil
}
func (s *UserService) GetInstructorPricing(ctx context.Context, user_id uuid.UUID) (*domain.Pricing, error) {
	//First get the instructor_profile id.
	instructor_profile_id, err := s.repo.GetInstructorProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	var pricing domain.Pricing

	exists := s.repo.CheckIfPricingExists(ctx, *instructor_profile_id)
	if exists {
		return s.repo.GetInstructorPricing(ctx, *instructor_profile_id)
	}

	return &pricing, nil
}

func (s *UserService) InsertInstructorVideoUrl(ctx context.Context, video_url string, upload_id string, user_id uuid.UUID) (*string, error) {
	profile_id, err := s.repo.GetProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	ins_profile_id, err := s.repo.GetInstructorProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get instructor profile id from user id")
	}

	exists, err := s.repo.IsInstructorVideoAvailable(ctx, *ins_profile_id)
	if err != nil {
		return nil, errors.New("could not get instructor profile id from user id")
	}

	var video_id uuid.UUID

	if exists {
		video_id, err = s.repo.InsertInstructorVideoUrl(ctx, video_url, upload_id, *ins_profile_id)

		if err != nil {
			return nil, fmt.Errorf("failed to insert video url: %w", err)
		}
	} else {
		video_id, err = s.repo.CreateNewInstructorIntro(ctx, video_url, upload_id, *ins_profile_id)
		if err != nil {
			return nil, fmt.Errorf("failed to insert video url: %w", err)
		}
	}

	err = s.repo.InsertInstructorIntroVideoId(ctx, video_id, *ins_profile_id)
	if err != nil {
		return nil, fmt.Errorf("failed to insert video id: %w", err)
	}

	var profileProgressData domain.InstructorProfileProgress
	profileProgressData.Feature = "video_url"
	profileProgressData.Step = 4
	profileProgressData.ProfileId = *profile_id

	_, err = s.ProfileProgressTrackingService.InsertInstructorProfileProgress(ctx, &profileProgressData)
	if err != nil {
		return nil, errors.New("could not insert profile progress")
	}

	return &video_url, nil
}

func (s *UserService) GetInstructorProfileProgress(ctx context.Context, userId uuid.UUID) (*domain.InstructorProfileProgress, error) {
	//Get the profile id from the user id
	profile_id, err := s.repo.GetProfileIdByUserId(ctx, userId)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	//Fetch the profile progress
	profileProgress, err := s.ProfileProgressTrackingService.GetInstructorProfileProgress(ctx, *profile_id)

	if err != nil {
		return nil, errors.New("could not get profile progress")
	}

	return profileProgress, nil
}

func (s *UserService) InsertInstructorAvailability(ctx context.Context, availabilities []domain.InstructorAvailability, userID uuid.UUID, removedDays []string) ([]domain.InstructorAvailability, error) {
	profile_id, err := s.repo.GetProfileIdByUserId(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("could not get profile id from user id: %w", err)
	}

	instructor_profile_id, err := s.repo.GetInstructorProfileIdByUserId(ctx, userID)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	var inserted []domain.InstructorAvailability

	for _, dayAvailability := range availabilities {

		exist, err := s.repo.IsAvailable(ctx, *instructor_profile_id, dayAvailability.Day)
		if err != nil {

			return nil, err
		}

		if !exist {
			record, err := s.repo.InsertInstructorAvailability(ctx, &dayAvailability, *instructor_profile_id)
			if err != nil {
				return nil, fmt.Errorf("failed to insert availability for day %s: %w", dayAvailability.Day, err)
			}

			inserted = append(inserted, *record)
		} else {
			updatedAvailability := domain.InstructorAvailability{
				Timezone:     dayAvailability.Timezone,
				Day:          dayAvailability.Day,
				Availability: dayAvailability.Availability,
			}

			updateData := &domain.InstructorAvaiabilityWithProfileID{
				InstructorAvailability: updatedAvailability,
				TutorID:                *instructor_profile_id,
			}

			updateData, err = s.repo.UpdateInstructorAvailability(ctx, updateData)
			if err != nil {
				return nil, fmt.Errorf("failed to update availability for day %s: %w", dayAvailability.Day, err)
			}

			newRecord := domain.InstructorAvailability{
				Id:           updateData.Id,
				Timezone:     updateData.Timezone,
				Day:          updateData.Day,
				Availability: updateData.Availability,
			}

			inserted = append(inserted, newRecord)
		}
	}

	for _, day := range removedDays {
		err = s.repo.DeleteInstructorAvailabilityByDay(ctx, day)
		if err != nil {
			return nil, errors.New("could not remove instructor availability")
		}
	}

	var profileProgressData domain.InstructorProfileProgress
	profileProgressData.Feature = "availability"
	profileProgressData.Step = 5
	profileProgressData.ProfileId = *profile_id

	_, err = s.ProfileProgressTrackingService.InsertInstructorProfileProgress(ctx, &profileProgressData)
	if err != nil {
		return nil, errors.New("could not insert profile progress")
	}

	return inserted, nil
}

func (s *UserService) UpdateMuxData(ctx context.Context, video *domain.IntroVideo) (*domain.IntroVideo, error) {
	return s.repo.UpdateMuxData(ctx, video)
}

func (s *UserService) GetCompleteInstructorProfile(ctx context.Context, userId uuid.UUID) (*domain.InstructorProfileAggregate, error) {
	profile, err := s.repo.GetCompleteInstructorProfileByUserId(ctx, userId)
	if err != nil {
		return nil, err
	}
	if profile.BasicInfo.ProfilePic != "" {
		presignedURL, err := s.awsService.GetPreSignedURLRead(profile.BasicInfo.ProfilePic)
		if err != nil {
			return nil, err
		}
		profile.BasicInfo.ProfilePic = presignedURL
	}
	return profile, nil
}

func (s *UserService) UpdatePassword(ctx context.Context, oldpass string, newPass string, us uuid.UUID) error {

	user, err := s.repo.GetUserById(ctx, us)
	if err != nil {

		return err
	}
	if oldpass == newPass {
		return domain.ErrSamePassword

	}

	err = util.CheckPasswordHash(oldpass, user.Password)

	if err != nil {

		return domain.ErrWrongCurrentPassword

	}

	newPassHased, err := util.HashPassword(newPass)

	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	err = s.repo.UpdatePassword(ctx, newPassHased, user.ID)

	if err != nil {
		return err
	}

	return nil

}

func (s *UserService) UpdateProfile(ctx context.Context, profile *domain.Profile) error {

	return s.repo.UpdateProfile(ctx, profile)

}

func (s *UserService) UpdateBasicInstructorInfo(ctx context.Context, userId uuid.UUID, basicInfo *domain.InstructorBasicInfo) error {
	profileId, err := s.repo.GetProfileIdByUserId(ctx, userId)
	if err != nil {
		return err
	}

	return s.repo.UpdateBasicInstructorInfo(ctx, *profileId, basicInfo)
}

func (s *UserService) UpdateInstructorAboutsAndSkills(ctx context.Context, userId uuid.UUID, abouts *domain.InstructorAboutUpdate) error {
	//First get the instructor profile id.
	instructorProfileId, err := s.repo.GetInstructorProfileIdByUserId(ctx, userId)
	if err != nil {
		return fmt.Errorf("could not get profile id from user id %w", err)
	}

	exists, err := s.repo.IsInstructorVideoAvailable(ctx, *instructorProfileId)
	if err != nil {
		return errors.New("could not get instructor profile id from user id")
	}

	var video_id uuid.UUID

	if exists {
		video_id, err = s.repo.InsertInstructorVideoUrl(ctx, abouts.VideoUrl, abouts.UploadId, *instructorProfileId)

		if err != nil {
			return fmt.Errorf("failed to insert video url: %w", err)
		}
	} else {
		video_id, err = s.repo.CreateNewInstructorIntro(ctx, abouts.VideoUrl, abouts.UploadId, *instructorProfileId)
		if err != nil {
			return fmt.Errorf("failed to insert video url: %w", err)
		}
	}

	err = s.repo.InsertInstructorIntroVideoId(ctx, video_id, *instructorProfileId)
	if err != nil {
		return fmt.Errorf("failed to insert video id: %w", err)
	}

	// Update the instructor abouts that are in 'profile' table
	err = s.repo.UpdateInstructorAbouts(ctx, userId, abouts)
	if err != nil {
		return fmt.Errorf("could not update bio and linkedin %w", err)
	}

	// Update the instructor skills that are in 'instructor_profile' table
	err = s.repo.UpdateInstructorSkills(ctx, *instructorProfileId, abouts)
	if err != nil {
		return fmt.Errorf("could not update instructor skills %w", err)
	}

	// Insert new languages of instructor
	for _, languageId := range abouts.NewLanguages {
		parsedLanguageId, err := uuid.Parse(languageId)
		if err != nil {
			return fmt.Errorf("could not parse language id %w", err)
		}
		exists := s.repo.CheckIfLanguageExists(ctx, parsedLanguageId)
		if !exists {
			return fmt.Errorf("language doesn't exist %w", err)
		}

		err = s.repo.InsertInstructorLangauge(ctx, *instructorProfileId, parsedLanguageId)
		if err != nil {
			return err
		}
	}

	//insert new course categories of instructor
	for _, categoryId := range abouts.NewCategories {
		parsedCategoryId, err := uuid.Parse(categoryId)
		if err != nil {
			return fmt.Errorf("could not parse course category id %w", err)
		}
		exists := s.repo.CheckIfCategoryExists(ctx, parsedCategoryId)
		if !exists {
			return fmt.Errorf("course category doesn't exist %w", err)
		}

		err = s.repo.InsertInstructorCourseCategory(ctx, *instructorProfileId, parsedCategoryId)
		if err != nil {
			return fmt.Errorf("could not insert instructor course category %w", err)
		}
	}

	// Delete languages of instructor
	for _, languageId := range abouts.DeletedLanguages {
		parsedLanguageId, err := uuid.Parse(languageId)
		if err != nil {
			return fmt.Errorf("could not parse language id %w", err)
		}

		err = s.repo.DeleteInstructorLanguage(ctx, *instructorProfileId, parsedLanguageId)
		if err != nil {
			return err
		}
	}

	//Delete course categories of instructor
	for _, categoryId := range abouts.DeletedCategories {
		parsedCategoryId, err := uuid.Parse(categoryId)
		if err != nil {
			return fmt.Errorf("could not parse course category id %w", err)
		}

		err = s.repo.DeleteInstructorCourseCategories(ctx, *instructorProfileId, parsedCategoryId)
		if err != nil {
			return fmt.Errorf("could not delete instructor course category %w", err)
		}
	}

	return nil
}

func (s *UserService) UpdateInstructorCertificate(ctx context.Context, userId uuid.UUID, certificaitonData *domain.InstructorCertificationUpdate) error {
	//First get the instructor profile id.
	instructorProfileId, err := s.repo.GetInstructorProfileIdByUserId(ctx, userId)
	if err != nil {
		return fmt.Errorf("could not get profile id from user id %w", err)
	}

	// seperate new and old certificates
	var newCertificates []domain.Certificate
	var oldCertificates []domain.Certificate

	for _, cert := range certificaitonData.Certifications {
		if cert.Id == "" {
			newCertificates = append(newCertificates, cert)
		} else {
			oldCertificates = append(oldCertificates, cert)
		}
	}

	// Insert new certificates
	for i := range newCertificates {
		_, err := s.repo.InsertInstructorCertification(ctx, &newCertificates[i], *instructorProfileId)

		if err != nil {
			return fmt.Errorf("failed to insert new certification: %w", err)
		}
	}

	// Update old certificates
	for i := range oldCertificates {
		err := s.repo.UpdateInstructorCertificate(ctx, *instructorProfileId, &oldCertificates[i])
		if err != nil {
			return fmt.Errorf("failed to update old certificate: %w", err)
		}
	}

	// Delete certificates
	for _, certId := range certificaitonData.DeletedCertificateIds {
		parsedCertId, err := uuid.Parse(certId)
		if err != nil {
			return fmt.Errorf("could not parse certificate id %w", err)
		}

		err = s.repo.DeleteInstructorCertificate(ctx, *instructorProfileId, parsedCertId)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *UserService) UpdateInstructorEducation(ctx context.Context, userId uuid.UUID, educationData *domain.InstructorEducationUpdate) error {
	//First get the instructor profile id.
	instructorProfileId, err := s.repo.GetInstructorProfileIdByUserId(ctx, userId)
	if err != nil {
		return fmt.Errorf("could not get profile id from user id %w", err)
	}

	// seperate new and old certificates
	var newEducations []domain.Education
	var oldEducations []domain.Education

	for _, edu := range educationData.Educations {
		if edu.Id == "" {
			newEducations = append(newEducations, edu)
		} else {
			oldEducations = append(oldEducations, edu)
		}
	}

	// Insert new education
	for i := range newEducations {
		_, err := s.repo.InsertInstructorEducation(ctx, &newEducations[i], *instructorProfileId)

		if err != nil {
			return fmt.Errorf("failed to insert new education: %w", err)
		}
	}

	// Update old education
	for i := range oldEducations {
		err := s.repo.UpdateInstructorEducation(ctx, *instructorProfileId, &oldEducations[i])
		if err != nil {
			return fmt.Errorf("failed to update old education: %w", err)
		}
	}

	// Delete education
	for _, eduId := range educationData.DeletedEducationIds {
		parsedEduId, err := uuid.Parse(eduId)
		if err != nil {
			return fmt.Errorf("could not parse education id %w", err)
		}

		err = s.repo.DeleteInstructorEducation(ctx, *instructorProfileId, parsedEduId)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *UserService) UpdateCompleteInstructorProfile(ctx context.Context, userId uuid.UUID, completeProfileData *domain.CompleteInstructorProfileUpdate) error {
	err := s.UpdateBasicInstructorInfo(ctx, userId, &completeProfileData.BasicInfo)
	if err != nil {
		return fmt.Errorf("basic info updation failed %w", err)
	}

	err = s.UpdateInstructorAboutsAndSkills(ctx, userId, &completeProfileData.Abouts)
	if err != nil {
		return fmt.Errorf("about and skills updation failed %w", err)
	}

	err = s.UpdateInstructorCertificate(ctx, userId, &completeProfileData.Certifications)
	if err != nil {
		return fmt.Errorf("certifications updation failed %w", err)
	}

	err = s.UpdateInstructorEducation(ctx, userId, &completeProfileData.Educations)
	if err != nil {
		return fmt.Errorf("educations updation failed %w", err)
	}

	return nil
}

func (s *UserService) GetEmailFromUserID(ctx context.Context, id uuid.UUID) (string, error) {
	return s.repo.GetEmailFromUserID(ctx, id)
}
func (s *UserService) GetEmailFromProfileID(ctx context.Context, id uuid.UUID) (string, error) {
	return s.repo.GetEmailFromProfileID(ctx, id)
}

func (s *UserService) GetOTP(ctx context.Context, otpCode string) (*domain.OTP, error) {
	return s.repo.GetOTP(ctx, otpCode)
}

func (s *UserService) CreateOTP(ctx context.Context, otp *domain.OTP) (*domain.OTP, error) {
	return s.repo.CreateOTP(ctx, otp)
}
func (s *UserService) VerifyYourEmail(ctx context.Context, userID uuid.UUID) error {

	//getProfileID from userId

	profile, err := s.repo.GetBasicProfileByUserID(ctx, &userID)
	if err != nil {
		return err
	}

	otp := &domain.OTP{
		Token:             uuid.New(),
		CustomerProfileID: profile.ID,
	}

	_, err = s.CreateOTP(ctx, otp)
	if err != nil {
		fmt.Printf("Error in creating otp : %v\n", err)
		return err
	}

	notif := &domain.Notification{
		Title:      "Email Verification",
		Channel:    "email",
		EventType:  "user_created",
		Category:   "system",
		Status:     "unread",
		ReceiverID: otp.CustomerProfileID,
		Receiver: domain.MapType{
			"email": profile.Email,
		},
		Metadata: domain.MapType{
			"body": map[string]any{
				"Header":     "Verify Your Email",
				"Message":    "To verify click the link below",
				"ButtonURL":  fmt.Sprintf("%s/verification?token=%s&type=email", os.Getenv("URL"), otp.Token.String()),
				"ButtonText": "Verify Your Email",
			},
		},
	}

	if _, err := s.notificationService.CreateNotification(ctx, notif); err != nil {
		return err
	} else {
		log.Printf("notification created for user")
	}
	return nil
}

func (s *UserService) UseOTP(ctx context.Context, token string) error {
	return s.repo.UseOTP(ctx, token)
}
func (s *UserService) CreateOtpForPhone(ctx context.Context, userID uuid.UUID) (*domain.OTP, error) {

	//getProfileID from userId

	profile, err := s.repo.GetBasicProfileByUserID(ctx, &userID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.DeleteExistingOTP(ctx, profile.ID, profile.PhoneNumber); err != nil {

		return nil, fmt.Errorf("error deleting existing OTP: %w", err)
	}
	otp := &domain.OTP{
		Otp:               utils.GenerateRandomNumber(),
		CustomerProfileID: profile.ID,
		PhoneNumber:       profile.PhoneNumber,
	}

	otp, err = s.CreateOTP(ctx, otp)
	if err != nil {
		fmt.Printf("Error in creating otp : %v\n", err)
		return nil, err
	}

	notif := &domain.Notification{
		Title:      "Phone Verification",
		Subtitle:   fmt.Sprintf("Verify your Phone, Your OTP code is %s", otp.Otp),
		Channel:    "sms",
		EventType:  "phone_verification",
		Category:   "system",
		Status:     "unread",
		ReceiverID: otp.CustomerProfileID,
		Receiver: domain.MapType{
			"phone": profile.PhoneNumber,
		},
	}

	if _, err := s.notificationService.CreateNotification(ctx, notif); err != nil {
		return otp, err
	} else {
		log.Printf("notification created for user")
	}
	return otp, nil
}
func (s *UserService) CreateOtpForPhoneSessionBooking(ctx context.Context, phoneOtp domain.PhoneOtp) (*domain.OTP, error) {

	profile, err := s.repo.GetBasicProfileByUserID(ctx, &phoneOtp.UserID)
	if err != nil {
		return nil, err
	}

	otp := &domain.OTP{
		Otp:               utils.GenerateRandomNumber(),
		CustomerProfileID: profile.ID,
		PhoneNumber:       phoneOtp.PhoneNumber,
	}

	otp, err = s.CreateOTP(ctx, otp)
	if err != nil {
		fmt.Printf("Error in creating otp : %v\n", err)
		return nil, err
	}

	notif := &domain.Notification{
		Title:      "Phone Verification",
		Subtitle:   fmt.Sprintf("Verify your Phone, Your OTP code is %s", otp.Otp),
		Channel:    "sms",
		EventType:  "phone_verification",
		Category:   "system",
		Status:     "unread",
		ReceiverID: phoneOtp.UserID,
		Receiver: domain.MapType{
			"phone": phoneOtp.PhoneNumber,
		},
	}

	if _, err := s.notificationService.CreateNotification(ctx, notif); err != nil {
		return otp, err
	} else {
		log.Printf("notification created for user")
	}
	return otp, nil
}
func (s *UserService) VerifyPhoneByOtp(ctx context.Context, otp string) error {

	ok, err := s.repo.IsOTPValid(ctx, otp)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrExpiredToken

	}
	err = s.repo.VerifyPhoneByOtp(ctx, otp)
	if err != nil {
		return err
	}
	err = s.repo.UsePhoneOTP(ctx, otp)

	if err != nil {
		return err
	}
	return nil

}
func (s *UserService) VerifyPhoneByOtpForSessionBooking(ctx context.Context, otp domain.OTP) error {

	ok, err := s.repo.IsOTPValidForSessionBooking(ctx, otp)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrExpiredOTP

	}

	err = s.repo.UsePhoneOTP(ctx, otp.Otp)

	if err != nil {
		return err
	}
	return nil

}

func (s *UserService) VerifyEmailByToken(ctx context.Context, token string) error {

	ok, err := s.repo.IsOTPTokenValid(ctx, token)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrExpiredToken

	}
	err = s.repo.VerifyEmailByToken(ctx, token)
	if err != nil {
		return err
	}
	err = s.repo.UseOTP(ctx, token)

	if err != nil {
		return err
	}
	return nil

}

func (s *UserService) GetUnverifiedProfiles(ctx context.Context) ([]domain.Profile, error) {
	return s.repo.GetUnverifiedProfiles(ctx)
}

func (s *UserService) GetOtpFromProfileID(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	return s.repo.GetOtpFromProfileID(ctx, id)
}

func (s *UserService) RequestToVerifyPhoneNumber(ctx context.Context, profileId uuid.UUID) error {
	userId, err := s.GetUserIdByProfileId(ctx, profileId)
	if err != nil {
		return err
	}
	notif := &domain.Notification{
		Title:      "Phone Verification Required",
		Subtitle:   "You need to verify your phone number to be a verified instructor",
		Channel:    "in-app",
		EventType:  "phone_verification",
		Category:   "system",
		Status:     "unread",
		ReceiverID: *userId,
	}

	if _, err := s.notificationService.CreateNotification(ctx, notif); err != nil {
		return err
	} else {
		log.Printf("notification created for user")
	}
	return nil

}
func (s *UserService) RequestToVerifyEmail(ctx context.Context, profileId uuid.UUID) error {
	userId, err := s.GetUserIdByProfileId(ctx, profileId)
	if err != nil {
		return err
	}
	notif := &domain.Notification{
		Title:      "Email Verification Required",
		Subtitle:   "You need to verify your email to start publishing course and taking session",
		Channel:    "in-app",
		EventType:  "phone_verification",
		Category:   "system",
		Status:     "unread",
		ReceiverID: *userId,
	}

	if _, err := s.notificationService.CreateNotification(ctx, notif); err != nil {
		return err
	} else {
		log.Printf("notification created for user")
	}
	return nil

}
func (s *UserService) GetUserIdByProfileId(ctx context.Context, id uuid.UUID) (*uuid.UUID, error) {
	return s.repo.GetUserIdByProfileId(ctx, id)
}

func (s *UserService) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	return s.repo.DeleteUser(ctx, userID)
}
func (s *UserService) GetInstructorStats(ctx context.Context, instructorID uuid.UUID) (*domain.InstructorStats, error) {

	stats, err := s.repo.GetInstructorStats(ctx, instructorID)
	if err != nil {

		return nil, err
	}
	revenue, err := s.PaymentService.GetTotalRevenue(ctx, instructorID)
	if err != nil {
		return nil, err
	}
	stats.Revenue = revenue

	return stats, nil

}

func (s *UserService) UpdateInstructorAvailability(ctx context.Context, availability *domain.InstructorAvaiabilityWithProfileID) (*domain.InstructorAvaiabilityWithProfileID, error) {

	profile_id, err := s.repo.GetInstructorProfileIdByUserId(ctx, availability.TutorID)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	availability.TutorID = *profile_id

	exist, err := s.repo.IsAvailable(ctx, availability.TutorID, availability.Day)
	if err != nil {

		return nil, err
	}

	if !exist {
		return s.repo.UpdateInsertInstructorAvailability(ctx, availability)
	}
	return s.repo.UpdateInstructorAvailability(ctx, availability)
}
func (s *UserService) GetInstructorAvailability(ctx context.Context, tutorID uuid.UUID) ([]*domain.InstructorAvaiabilityWithProfileID, error) {

	profile_id, err := s.repo.GetInstructorProfileIdByUserId(ctx, tutorID)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	tutorID = *profile_id
	result, err := s.repo.GetInstructorAvailability(ctx, tutorID)
	if err != nil {
		return nil, err
	}
	return result, err
}
func (s *UserService) DeleteInstructorAvailability(ctx context.Context, ID uuid.UUID) error {
	return s.repo.DeleteInstructorAvailability(ctx, ID)
}
func (s *UserService) GetAllUsers(ctx context.Context, page, size uint64, searchTerm, roleType string) ([]*domain.UserList, int, error) {
	return s.repo.GetAllUsers(ctx, page, size, searchTerm, roleType)
}
func (s *UserService) GetUsersDetailsFromID(ctx context.Context, id uuid.UUID) (*domain.UserList, error) {
	return s.repo.GetUsersDetailsFromID(ctx, id)
}
func (s *UserService) GetUserStatsForAdmin(ctx context.Context) (*domain.AdminStats, error) {
	return s.repo.GetUserStatsForAdmin(ctx)
}
func (s *UserService) GetInstructorsForAdminPaginated(ctx context.Context, searchTerm string, page, size uint64) ([]*domain.AdminInstructorList, int, error) {

	return s.repo.GetInstructorsForAdminPaginated(ctx, searchTerm, page, size)
}

func (s *UserService) GetInstructorListForAdmin(ctx context.Context) ([]*domain.AdminInstructorList, error) {
	return s.repo.GetInstructorListForAdmin(ctx)
}

func (s *UserService) GetStudentListForInstructor(ctx context.Context, instructorID uuid.UUID) ([]*domain.InstructorStudentList, error) {
	list, err := s.repo.GetStudentListForInstructor(ctx, instructorID)
	if err != nil {
		return nil, err
	}
	for _, student := range list {
		if student.ProfilePic != "" {
			presignedURL, err := s.awsService.GetPreSignedURLRead(student.ProfilePic)
			if err != nil {
				return nil, err
			}
			student.ProfilePic = presignedURL
		}

	}
	return list, nil
}

func (s *UserService) GetStudentsGroupedInCourses(ctx context.Context, instructorID uuid.UUID) ([]*domain.InstructorCourseListWithStudent, error) {
	list, err := s.repo.GetStudentsGroupedInCourses(ctx, instructorID)
	if err != nil {
		return nil, err
	}
	for i := range list {

		for std_idx := range list[i].Students {
			if list[i].Students[std_idx].ProfilePic != "" {
				presignedURL, err := s.awsService.GetPreSignedURLRead(list[i].Students[std_idx].ProfilePic)
				if err != nil {
					return nil, err
				}
				list[i].Students[std_idx].ProfilePic = presignedURL
			}
		}
	}

	return list, nil
}
func (s *UserService) GetInstructorDetailsByAdminFromProfileId(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfileAggregate, error) {

	profile, err := s.repo.GetInstructorDetailsByInstructorProfileId(ctx, profileID)
	if err != nil {
		return nil, err
	}

	for _, cer := range profile.Certifications {
		presignedURL, err := s.awsService.GetPreSignedURLRead(cer.CertificateFileUrl)
		if err != nil {
			return nil, err
		}
		cer.CertificateFileUrl = presignedURL

	}
	for _, edu := range profile.Educations {
		presignedURL, err := s.awsService.GetPreSignedURLRead(edu.DegreeCertificateUrl)
		if err != nil {
			return nil, err
		}
		edu.DegreeCertificateUrl = presignedURL

	}

	return profile, nil
}
func (s *UserService) UpdateInstructorStatus(ctx context.Context, profileID uuid.UUID) error {

	verification, err := s.repo.GetVerificationFromProfileID(ctx, profileID)
	if err != nil {
		return err
	}

	if !verification.EmailVerified && !verification.PhoneNumberVerified {
		return domain.ErrEmailPhoneNotVerified
	}

	err = s.repo.UpdateInstructorStatus(ctx, profileID)
	if err != nil {
		return err
	}
	userID, err := s.repo.GetUserIDFromInstructorProfileID(ctx, &profileID)
	if err != nil {
		return err
	}

	go func(id uuid.UUID) {
		ctx := context.Background()

		notifInAppTutor := &domain.Notification{
			Title:      "Profile Verified",
			Subtitle:   "Your profile has been verified by the admin. You can now publish courses.",
			Channel:    "in-app",
			EventType:  "profile_verified",
			Category:   "message",
			Status:     "unread",
			ReceiverID: userID,
		}
		if _, err := s.notificationService.CreateNotification(ctx, notifInAppTutor); err != nil {
			log.Println("notification error:", err)
		}
	}(userID)
	return nil
}
func (s *UserService) IsEmailVerified(ctx context.Context, userID uuid.UUID) (bool, error) {
	return s.repo.IsEmailVerified(ctx, userID)
}
func (s *UserService) GetInstructorProfileIDFromCourseID(ctx context.Context, courseID uuid.UUID) (uuid.UUID, error) {
	return s.repo.GetInstructorProfileIDFromCourseID(ctx, courseID)
}
func (s *UserService) GetInstructorProfileIdByUserId(ctx context.Context, id uuid.UUID) (*uuid.UUID, error) {
	return s.repo.GetInstructorProfileIdByUserId(ctx, id)
}
func (s *UserService) UpdateInstructorOverallRating(ctx context.Context) error {

	instructorRating, err := s.RatingsRepo.GetInstructorRating(ctx)

	if err != nil {

		return err
	}
	for _, ir := range instructorRating {

		err = s.repo.UpdateInstructorRating(ctx, ir)
		if err != nil {
			return err
		}

	}

	return nil

}
func (s *UserService) UpdateSessionInstructorRating(ctx context.Context) error {

	instructorRating, err := s.RatingsRepo.GetSessionRating(ctx)

	if err != nil {

		return err
	}
	for _, ir := range instructorRating {

		err = s.repo.UpdateRating(ctx, ir)
		if err != nil {
			return err
		}

	}

	return nil

}

func (s *UserService) GetCountOfUnverifiedInstructorProfileAndUnverifiedCourses(ctx context.Context) (*domain.Counts, error) {
	unverifiedInstructor, err := s.repo.GetCountOfUnverifiedInstructorProfile(ctx)
	if err != nil {
		return nil, err
	}
	unverifiedCourses, err := s.course.GetCountOfPendingReviewCourses(ctx)
	if err != nil {
		return nil, err
	}
	return &domain.Counts{UnverifiedInstructorCount: unverifiedInstructor,
		PendingReviewCoursesCount: unverifiedCourses}, err
}
