package domain

import "time"

type CourseCategory struct {
	CourseCategoryId uint
	categoryName     string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        time.Time
}
