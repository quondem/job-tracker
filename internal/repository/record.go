package repository

import (
	"time"

	"github.com/quondem/job-tracker/internal/model"
)

type applicationRecord struct {
	ID         int64     `db:"id"`
	UserID     int64     `db:"user_id"`
	Company    string    `db:"company"`
	Position   string    `db:"position"`
	VacancyURL string    `db:"vacancy_url"`
	SalaryMin  *int      `db:"salary_min"`
	SalaryMax  *int      `db:"salary_max"`
	Status     string    `db:"status"`
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
}

func (r applicationRecord) toModel() model.Application {
	return model.Application{
		ID:         r.ID,
		UserID:     r.UserID,
		Company:    r.Company,
		Position:   r.Position,
		VacancyURL: r.VacancyURL,
		SalaryMin:  r.SalaryMin,
		SalaryMax:  r.SalaryMax,
		Status:     model.ApplicationStatus(r.Status),
		CreatedAt:  r.CreatedAt,
		UpdatedAt:  r.UpdatedAt,
	}
}

func toModels(records []applicationRecord) []model.Application {
	res := make([]model.Application, 0, len(records))
	for _, r := range records {
		res = append(res, r.toModel())
	}
	return res
}
