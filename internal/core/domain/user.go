package domain

import "time"

type User struct {
	UserID    uint
	UserName  string
	Password  string
	RoleId    uint
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
