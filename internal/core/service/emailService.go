package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type EmailService struct{}

func NewEmailService() *EmailService {
	return &EmailService{}
}

func (es *EmailService) SendReviewEmail(toemail string, reviewToken uuid.UUID) error {
	apiKey := os.Getenv("RESEND_API_KEY")
	url := "https://api.resend.com/emails"

	email := domain.EmailRequest{
		From:    "noreply@brainztechs.com",
		To:      toemail,
		Subject: "CONGRATULATIONS ON COMPLETING THE COURSE",
		Text:    fmt.Sprintf("Thanks for completing the course! Please share your feedback here:\n\nhttp://192.168.1.76:8081/api/review-rating?token=%s", reviewToken),
	}

	body, err := json.Marshal(email)
	if err != nil {
		return err
	}

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("email sending failed: %v", resp.Status)
	}

	return nil
}

func (es *EmailService) SignUpEmail(user *domain.UserAggregate, verifyToken uuid.UUID) error {
	apiKey := os.Getenv("RESEND_API_KEY")
	url := "https://api.resend.com/emails"

	email := domain.EmailRequest{
		From:    "noreply@brainztechs.com",
		To:      user.Profile.Email,
		Subject: "Welcome to EduQuest! Your learning journey begins now",
		Text:    fmt.Sprintf("Hi %s \n\n Welcome to EduQuest.\n\n To Verify your account Click on the following url: \n\nhttp://192.168.1.76:8081/api/auth/verify-profile?token=%s", user.Profile.FirstName, verifyToken),
	}

	body, err := json.Marshal(email)
	if err != nil {
		return err
	}

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("email sending failed: %v", resp.Status)
	}

	return nil
}
func (es *EmailService) CourseEnrollementEmailForStudent(studentProfile *domain.Profile, courseDetail *domain.Courses) error {
	apiKey := os.Getenv("RESEND_API_KEY")
	url := "https://api.resend.com/emails"

	email := domain.EmailRequest{
		From:    "noreply@brainztechs.com",
		To:      studentProfile.Email,
		Subject: fmt.Sprintf("You’re enrolled in %s ! Welcome to your new course", courseDetail.CourseTitle),
		Text:    fmt.Sprintf("Hi %s \n\n Welcome to %s on EduQuest.\n\n \n Whats inside the course\n\n %s", studentProfile.FirstName, courseDetail.CourseTitle, courseDetail.CourseDescription),
	}

	body, err := json.Marshal(email)
	if err != nil {
		return err
	}

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("email sending failed: %v", resp.Status)
	}

	return nil
}
func (es *EmailService) CourseEnrollementEmailForInstructor(course *domain.CourseWithInstructor) error {
	apiKey := os.Getenv("RESEND_API_KEY")
	url := "https://api.resend.com/emails"

	email := domain.EmailRequest{
		From:    "noreply@brainztechs.com",
		To:      course.Instructor.Email,
		Subject: "Great news! Your course has a new student",
		Text:    fmt.Sprintf("Hi %s \n\n Congratulations! A student has just enrolled in your course %s on EduQuest. Each enrollment is a step closer to building your teaching brand and reaching more learners.", course.Instructor.FirstName, course.CourseTitle),
	}

	body, err := json.Marshal(email)
	if err != nil {
		return err
	}

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("email sending failed: %v", resp.Status)
	}

	return nil
}
func (es *EmailService) RatingEmailForInstructor(course *domain.CourseWithInstructor, ratings domain.Rating) error {
	apiKey := os.Getenv("RESEND_API_KEY")
	url := "https://api.resend.com/emails"

	email := domain.EmailRequest{
		From:    "noreply@brainztechs.com",
		To:      course.Instructor.Email,
		Subject: "Your course just got a new review",
		Text:    fmt.Sprintf("Hi %s \n\n One of your students just submitted a review for your course %s on EduQuest. Here are the details of the ratings\n\n Clarity: \t %d\n Teaching Style: \t %d\n Engagement: \t %d\n Usefullness: \t %d\n Value Of Money: \t %d\n Comment: \t %s\n Overall:\t %f\n ", course.Instructor.FirstName, course.CourseTitle, ratings.Clarity, ratings.TeachingStyle, ratings.Engagement, ratings.Usefulness, ratings.ValueForMoney, *ratings.Comment, ratings.Overall),
	}

	body, err := json.Marshal(email)
	if err != nil {
		return err
	}

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("email sending failed: %v", resp.Status)
	}

	return nil
}

func (es *EmailService) EmailForUnverifiedProfile(profile *domain.Profile, verifyToken uuid.UUID) error {
	apiKey := os.Getenv("RESEND_API_KEY")
	url := "https://api.resend.com/emails"

	email := domain.EmailRequest{
		From:    "noreply@brainztechs.com",
		To:      profile.Email,
		Subject: "Please Verify your Profile",
		Text:    fmt.Sprintf("Hi %s \n\n We noticed that your profile of EduQuest is still unverified. Please verify your profile by clicking in the follwoing link\n\nClick on the following url: \n\nhttp://192.168.1.76:8081/api/auth/verify-profile?token=%s.", profile.FirstName, verifyToken),
	}

	body, err := json.Marshal(email)
	if err != nil {
		return err
	}

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("email sending failed: %v", resp.Status)
	}

	return nil
}
