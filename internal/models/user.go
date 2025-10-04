package models

import "time"

type User struct {
	Id           int
	UserId       string
	CreatedAt    time.Time
	DepartmentId int
	Role         Role
}

type Role string

const (
	hr       Role = "hr"
	owner    Role = "owner"
	employee Role = "employee"
)
