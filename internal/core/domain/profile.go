package domain

import "time"

type Profile struct {
	ProfileId   uint
	FirstName   string
	MiddleName  string
	LastName    string
	PhoneNumber string
	Email       string
	User_ID     uint
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   time.Time
}
