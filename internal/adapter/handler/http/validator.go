package http

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

func parseError(err error) []string {
	var errMsgs []string

	if errors.As(err, &validator.ValidationErrors{}) {
		for _, err := range err.(validator.ValidationErrors) {
			errMsgs = append(errMsgs, err.Error())
		}
	} else {
		errMsgs = append(errMsgs, err.Error())
	}

	return errMsgs
}

// ValidationErrorResponse converts validation errors to a structured JSON response
func ValidationErrorResponse(err error) map[string]string {
	errors := make(map[string]string)

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			// Generate user-friendly error messages
			switch e.Field() {
			case "Title":
				if e.Tag() == "required" {
					errors["Title"] = "Title is required."
				} else if e.Tag() == "min" {
					errors["Title"] = "Title must be at least 3 characters long."
				}
			case "Category":
				errors["category"] = "Category is required."
			case "Level":
				if e.Tag() == "required" {
					errors["level"] = "Level is required."
				} else if e.Tag() == "oneof" {
					errors["level"] = "Level should be beginner ,intermediate or advance."

				}
			case "Description":
				if e.Tag() == "required" {
					errors["description"] = "Description is required."
				} else if e.Tag() == "min" {
					errors["description"] = "Description must be at least 10 characters long."
				}

			case "ImageUrl":
				errors["image_url"] = "Image is required."
			case "Type":
				errors["type"] = "Type is required and must be 'video', 'pdf', or 'quiz'."

			case "VideoUrl":
				errors["video_url"] = "Content_url is required"
			case "PdfUrl":
				errors["pdf_url"] = "PDF URL is required."

			case "QuizUrl":
				errors["quiz_url"] = "Quiz URL is required."
			case "FirstName":
				errors["first_name"] = "Name must be at least 2 characters long."
			case "LastName":
				errors["last_name"] = "Name must be at least 2 characters long."
			case "Phonenumber":
				errors["phone"] = "Invalid phone number format"
			case "NewPassWord":
				if e.Tag() == "required" {
					errors["new_password"] = "New Password is required."
				} else if e.Tag() == "min" {
					errors["new_password"] = "Password must be at 8 characters long."

				}
			case "OldPassword":
				errors["old_password"] = "Old password is required."
			}

		}
	}

	return errors
}
