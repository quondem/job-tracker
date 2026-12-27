package handler

import (
	"time"

	"github.com/quondem/job-tracker/internal/model"
)

type createApplicationRequest struct {
	Company    string `json:"company"`
	Position   string `json:"position"`
	VacancyURL string `json:"vacancy_url"`
	SalaryMin  *int   `json:"salary_min"`
	SalaryMax  *int   `json:"salary_max"`
	Status     string `json:"status"`
}

func (r createApplicationRequest) toModel() model.CreateApplicationInput {
	return model.CreateApplicationInput{
		Company:    r.Company,
		Position:   r.Position,
		VacancyURL: r.VacancyURL,
		SalaryMin:  r.SalaryMin,
		SalaryMax:  r.SalaryMax,
		Status:     model.ApplicationStatus(r.Status),
	}
}

type updateApplicationRequest struct {
	Company    *string `json:"company"`
	Position   *string `json:"position"`
	VacancyURL *string `json:"vacancy_url"`
	SalaryMin  *int    `json:"salary_min"`
	SalaryMax  *int    `json:"salary_max"`
	Status     *string `json:"status"`
}

func (r updateApplicationRequest) toModel() model.UpdateApplicationInput {
	var status *model.ApplicationStatus
	if r.Status != nil {
		s := model.ApplicationStatus(*r.Status)
		status = &s
	}

	return model.UpdateApplicationInput{
		Company:    r.Company,
		Position:   r.Position,
		VacancyURL: r.VacancyURL,
		SalaryMin:  r.SalaryMin,
		SalaryMax:  r.SalaryMax,
		Status:     status,
	}
}

type applicationResponse struct {
	ID         int64     `json:"id"`
	Company    string    `json:"company"`
	Position   string    `json:"position"`
	VacancyURL string    `json:"vacancy_url"`
	SalaryMin  *int      `json:"salary_min"`
	SalaryMax  *int      `json:"salary_max"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func toApplicationResponse(a model.Application) applicationResponse {
	return applicationResponse{
		ID:         a.ID,
		Company:    a.Company,
		Position:   a.Position,
		VacancyURL: a.VacancyURL,
		SalaryMin:  a.SalaryMin,
		SalaryMax:  a.SalaryMax,
		Status:     string(a.Status),
		CreatedAt:  a.CreatedAt,
		UpdatedAt:  a.UpdatedAt,
	}
}

func toApplicationResponses(apps []model.Application) []applicationResponse {
	res := make([]applicationResponse, 0, len(apps))
	for _, a := range apps {
		res = append(res, toApplicationResponse(a))
	}
	return res
}
