package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type EnrollmentService struct {
	user                 port.UserService
	courseRepo           port.CourseRepository
	repo                 port.EnrollmentRepository
	lessonRepo           port.EnrollmentLessonRepository
	LessonService        port.LessonRepository
	EmailService         port.EmailService
	ProgressTrackingRepo port.ProgressTrackingRepository
	PaymentService       port.PaymentService
	notificationService  port.NotificationService
	AwsService           port.AwsService
}

func NewEnrollmentService(us port.UserService, Course port.CourseRepository, Repo port.EnrollmentRepository, lrepo port.EnrollmentLessonRepository, lsvc port.LessonRepository, es port.EmailService, psv port.ProgressTrackingRepository, ps port.PaymentService, notifSer port.NotificationService, awsService port.AwsService) *EnrollmentService {
	return &EnrollmentService{
		user:                 us,
		courseRepo:           Course,
		repo:                 Repo,
		lessonRepo:           lrepo,
		LessonService:        lsvc,
		EmailService:         es,
		ProgressTrackingRepo: psv,
		PaymentService:       ps,
		notificationService:  notifSer,
		AwsService:           awsService,
	}
}

func (Ens *EnrollmentService) Enroll(ctx context.Context, e *domain.Enrollments) (*domain.Enrollments, *domain.UserCourseProgress, error) {

	if e.CourseID != uuid.Nil && e.TransactionId == uuid.Nil {
		//User trying to access a free course
		coursePricing, err := Ens.courseRepo.GetCoursePricingType(ctx, e.CourseID)
		if err != nil {
			return nil, nil, err
		}
		if *coursePricing != "Free" {
			return nil, nil, fmt.Errorf("paid course cannot be enrolled by free")
		}
	}

	if e.TransactionId != uuid.Nil {
		transaction, err := Ens.repo.GetPaymentTransactionDetail(ctx, e.TransactionId)
		if err != nil {
			return nil, nil, fmt.Errorf("checkout session not found")
		}

		e.UserID = transaction.UserId
		e.CourseID = transaction.ProductId
	}

	coursePricing, err := Ens.courseRepo.GetCoursePricingType(ctx, e.CourseID)
	if err != nil {
		return nil, nil, err
	}

	if *coursePricing == "paid" && e.TransactionId == uuid.Nil {
		return nil, nil, fmt.Errorf("missing transaction id")
	}

	if *coursePricing == "Free" && e.CourseID == uuid.Nil {
		return nil, nil, fmt.Errorf("missing course id")
	}

	if e.TransactionId != uuid.Nil && *e.PaymentStatus == "COMPLETE" {
		err = Ens.repo.UpdatePaymentStatus(ctx, *e.PaymentStatus, e.TransactionId)
		if err != nil {
			return nil, nil, err
		}

		err = Ens.repo.UpdateIsCheckoutSessionCompletedToTrue(ctx, e.TransactionId)
		if err != nil {
			return nil, nil, err
		}
	}

	price, err := Ens.courseRepo.GetCoursePrice(ctx, e.CourseID)
	if err != nil {
		return nil, nil, err
	}

	// Bind and validate the request
	cp := &domain.UserCourseProgress{
		Id:       uuid.New(),
		CourseID: e.CourseID,
		UserId:   e.UserID,
	}
	e.ID = uuid.New()

	ess, cps, err := Ens.repo.InsertEnrolledStudent(ctx, e, cp)

	if err != nil {
		return nil, nil, err
	}
	courseWithInstructorDetail, err := Ens.courseRepo.GetCourseWithInstructorByID(ctx, cp.CourseID)
	if err != nil {
		return nil, nil, err
	}
	UpdateRevenue := domain.UpdateRevenueAmount{
		InstructorProfileID: courseWithInstructorDetail.InstructorProfileID,
		Amount:              *price,
	}
	err = Ens.PaymentService.AddAvailableRevenue(ctx, &UpdateRevenue)
	if err != nil {
		return nil, nil, err
	}
	err = Ens.PaymentService.AddToTotalRevenue(ctx, &UpdateRevenue)
	if err != nil {
		return nil, nil, err
	}

	err = Ens.courseRepo.UpdateEnrolledStudents(ctx, e.CourseID)
	if err != nil {
		return nil, nil, err
	}

	courseDetail, err := Ens.courseRepo.GetCourseByID(ctx, cp.CourseID)
	if err != nil {
		return nil, nil, err
	}
	StudentDetail, err := Ens.user.GetProfile(ctx, &e.UserID)
	if err != nil {
		return nil, nil, err
	}

	go func(studentProfile *domain.ProfileWithRole, courseDetail *domain.Courses, instructorDetails *domain.CourseWithInstructor) {

		ctx := context.Background()

		notifStudent := &domain.Notification{
			Title:      "You're Enrolled",
			Channel:    "email",
			EventType:  "student_enrolled",
			Category:   "system",
			Status:     "unread",
			ReceiverID: studentProfile.UserID,
			Receiver: domain.MapType{
				"email": studentProfile.Email,
			},
			Metadata: domain.MapType{
				"body": map[string]any{
					"Message": fmt.Sprintf("Hi %s \n\n you’re enrolled in %s ! Welcome to your new course.\n\n \n Whats inside the course\n\n %s ", studentProfile.FirstName, courseDetail.CourseTitle, courseDetail.CourseDescription),
				},
			},
		}

		notifInAppStudent := &domain.Notification{
			Title:      "Enrollment Confirmed",
			Subtitle:   fmt.Sprintf("You are enrolled in %s. Start learning now.", courseDetail.CourseTitle),
			Channel:    "in-app",
			EventType:  "student_enrolled",
			Category:   "message",
			Status:     "unread",
			ReceiverID: studentProfile.UserID,
		}

		notifInAppInstructor := &domain.Notification{
			Title:      "Great news! Your course has a new student",
			Subtitle:   fmt.Sprintf("New student enrolled in %s.", courseDetail.CourseTitle),
			Channel:    "in-app",
			EventType:  "student_enrolled",
			Category:   "message",
			Status:     "unread",
			ReceiverID: instructorDetails.Instructor.UserID,
		}
		notifInstructor := &domain.Notification{
			Title:      "Great news! Your course has a new student",
			Subtitle:   fmt.Sprintf("Congratulations! A student has just enrolled in your course %s on EduQuest.", instructorDetails.CourseTitle),
			Channel:    "email",
			EventType:  "student_enrolled",
			Category:   "system",
			Status:     "unread",
			ReceiverID: instructorDetails.Instructor.UserID,

			Metadata: domain.MapType{
				"body": map[string]any{
					"Message": fmt.Sprintf("Hi %s \n\n Congratulations! A student has just enrolled in your course %s on EduQuest. Each enrollment is a step closer to building your teaching brand and reaching more learners.", instructorDetails.Instructor.FirstName, instructorDetails.CourseTitle),
				},
			},
		}

		if _, err := Ens.notificationService.CreateNotification(ctx, notifStudent); err != nil {
			log.Println("notification error:", err)
		}

		if _, err := Ens.notificationService.CreateNotification(ctx, notifInstructor); err != nil {
			log.Println("notification error:", err)
		}
		if _, err := Ens.notificationService.CreateNotification(ctx, notifInAppStudent); err != nil {
			log.Println("notification error:", err)
		}
		if _, err := Ens.notificationService.CreateNotification(ctx, notifInAppInstructor); err != nil {
			log.Println("notification error:", err)
		}

	}(StudentDetail, courseDetail, courseWithInstructorDetail)

	return ess, cps, nil

}

func (Ens *EnrollmentService) IsStudentEnrolled(ctx context.Context, userID, courseId uuid.UUID) error {

	b, err := Ens.repo.GetEnrolledStudentIDByCourseId(ctx, courseId, userID)

	if err != nil {
		return err
	}

	if !b {
		return domain.ErrStudentNotEnrolled
	}

	return nil

}
func parseDurationString(s string) (time.Duration, error) {
	return time.ParseDuration(strings.ToLower(s))
}
func formatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%dh%dm%ds", h, m, s)
}

func (Ens *EnrollmentService) GetAllCourseListforEnrolledStudent(ctx context.Context, userID uuid.UUID, page, size uint64, filter string) ([]*domain.CourseListForEnrolledStudent, int, error) {

	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 9
	}

	courses, count, err := Ens.repo.GetCourseListOfEnrolledCourses(ctx, userID, page, size, filter)

	if err != nil {
		return nil, 0, err
	}
	for i := range courses {
		presignedURL, err := Ens.AwsService.GetPreSignedURLRead(courses[i].CoverImage)
		if err != nil {
			return nil, 0, err
		}
		courses[i].CoverImage = presignedURL
	}

	for _, course := range courses {

		courseDuration, err := Ens.courseRepo.GetCourseDurationFromCourseID(ctx, course.ID)
		if err != nil {
			return nil, 0, err
		}
		totalDuration, err := parseDurationString(courseDuration)
		if err != nil {
			return nil, 0, fmt.Errorf("invalid course duration format: %v", err)
		}

		lessonDurations, err := Ens.ProgressTrackingRepo.GetCompletedLessonsByCourseAndUser(ctx, course.ID, userID)
		if err != nil {
			return nil, 0, err
		}
		var completedDuration time.Duration
		for _, lesson := range lessonDurations {
			ld, err := parseDurationString(lesson.LessonDuration)
			if err != nil {
				return nil, 0, fmt.Errorf("invalid lesson duration format: %v", err)
			}
			completedDuration += ld
		}
		remaining := totalDuration - completedDuration
		course.TimeLeft = formatDuration(remaining)

		totalNumberOfLesson, err := Ens.LessonService.GetLessonCountByCourseID(ctx, course.ID)
		if err != nil {
			return nil, 0, err
		}

		if totalNumberOfLesson == 0 {
			return nil, 0, errors.New("totalNumberOfLesson is zero, cannot calculate progress")
		}

		lessonCompleted, err := Ens.ProgressTrackingRepo.GetCompletedLessonCountByCourseID(ctx, userID, course.ID)
		if err != nil {
			return nil, 0, err
		}
		course.TotalLesson = totalNumberOfLesson
		course.CompletedLesson = lessonCompleted

	}
	return courses, count, nil

}

func (ens *EnrollmentService) GetCountOfEnrolledStudent(ctx context.Context, courseId uuid.UUID) (int, error) {
	return ens.repo.GetCountOfEnrolledStudent(ctx, courseId)
}

func (ens *EnrollmentService) GetCountOfEnrolledActiveCompletedCourse(ctx context.Context, userID uuid.UUID) (*domain.CourseCount, error) {
	activeCourse, err := ens.repo.GetActiveCourse(ctx, userID)
	if err != nil {
		return nil, err
	}
	completedCourse, err := ens.repo.GetCountOfCompeltedCourse(ctx, userID)
	if err != nil {
		return nil, err
	}
	enrolledCourse, err := ens.repo.GetCountOfEnrolledCourse(ctx, userID)
	if err != nil {
		return nil, err
	}
	courseCount := &domain.CourseCount{
		ActiveCourse:    activeCourse,
		CompletedCourse: completedCourse,
		EnrolledCourse:  enrolledCourse,
	}
	return courseCount, nil
}
