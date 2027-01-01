package model

import (
	"errors"
	"time"
)

type ApplicationStatus string

const (
	StatusApplied   ApplicationStatus = "applied"
	StatusScreening ApplicationStatus = "screening"
	StatusTechnical ApplicationStatus = "technical"
	StatusFinal     ApplicationStatus = "final"
	StatusOffer     ApplicationStatus = "offer"
	StatusRejected  ApplicationStatus = "rejected"
)

func (s ApplicationStatus) IsValid() bool {
	switch s {
	case StatusApplied, StatusScreening, StatusTechnical, StatusFinal, StatusOffer, StatusRejected:
		return true
	default:
		return false
	}
}

var (
	ErrNotFound     = errors.New("application not found")
	ErrInvalidInput = errors.New("invalid input")
)

type Application struct {
	ID         int64
	UserID     int64
	Company    string
	Position   string
	VacancyURL string
	SalaryMin  *int
	SalaryMax  *int
	Status     ApplicationStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type CreateApplicationInput struct {
	Company    string
	Position   string
	VacancyURL string
	SalaryMin  *int
	SalaryMax  *int
	Status     ApplicationStatus
}

type UpdateApplicationInput struct {
	Company    *string
	Position   *string
	VacancyURL *string
	SalaryMin  *int
	SalaryMax  *int
	Status     *ApplicationStatus
}
