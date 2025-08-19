package port

import (
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type EmailService interface {
	SendReviewEmail(toemail string, reviewToken uuid.UUID) error
	SignUpEmail(user *domain.UserAggregate, verifyToken uuid.UUID) error
	CourseEnrollementEmailForStudent(studentProfile *domain.ProfileWithRole, courseDetail *domain.Courses) error
	RatingEmailForInstructor(course *domain.CourseWithInstructor, ratings domain.Rating) error
	CourseEnrollementEmailForInstructor(course *domain.CourseWithInstructor) error
	EmailForUnverifiedProfile(profile *domain.Profile, verifyToken uuid.UUID) error
}
