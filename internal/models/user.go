package models

import (
	"time"
)

type User struct {
	ID   int       `json:"id"`
	Name string    `json:"name"`
	DOB  time.Time `json:"dob"`
}

type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

type UserResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  int    `json:"age"`
}

// CalculateAge calculates age from DOB
func (u *User) CalculateAge() int {
	now := time.Now()
	years := now.Year() - u.DOB.Year()
	
	if now.YearDay() < u.DOB.YearDay() {
		years--
	}
	return years
}