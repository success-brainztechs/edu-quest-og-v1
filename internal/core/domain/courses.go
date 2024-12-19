package domain

import "time"

type Courses struct {
	CourseId          uint
	CourseTitle       string
	CategoryId        uint
	CourseLevel       string
	CourseDescription string
	CoverImage        string
	CreatedBy         uint
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         time.Time
}
