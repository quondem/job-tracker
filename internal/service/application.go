package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/quondem/job-tracker/internal/model"
)

type ApplicationRepository interface {
	GetAll(ctx context.Context, userID int64) ([]model.Application, error)
	GetByID(ctx context.Context, userID, id int64) (model.Application, error)
	Create(ctx context.Context, userID int64, input model.CreateApplicationInput) (model.Application, error)
	Update(ctx context.Context, userID, id int64, updateFn func(app *model.Application) error) (model.Application, error)
	Delete(ctx context.Context, userID, id int64) error
}

type ApplicationService struct {
	repo ApplicationRepository
}

func NewApplicationService(repo ApplicationRepository) *ApplicationService {
	return &ApplicationService{repo: repo}
}

func (s *ApplicationService) GetAll(ctx context.Context, userID int64) ([]model.Application, error) {
	return s.repo.GetAll(ctx, userID)
}

func (s *ApplicationService) GetByID(ctx context.Context, userID, id int64) (model.Application, error) {
	return s.repo.GetByID(ctx, userID, id)
}

func (s *ApplicationService) Create(ctx context.Context, userID int64, input model.CreateApplicationInput) (model.Application, error) {
	input.Company = strings.TrimSpace(input.Company)
	input.Position = strings.TrimSpace(input.Position)
	input.VacancyURL = strings.TrimSpace(input.VacancyURL)

	if input.Status == "" {
		input.Status = model.StatusApplied
	}

	if err := validateApplication(
		input.Company,
		input.Position,
		input.SalaryMin,
		input.SalaryMax,
		input.Status,
	); err != nil {
		return model.Application{}, err
	}

	return s.repo.Create(ctx, userID, input)
}

func (s *ApplicationService) Update(ctx context.Context, userID, id int64, input model.UpdateApplicationInput) (model.Application, error) {
	return s.repo.Update(ctx, userID, id, func(app *model.Application) error {
		if input.Company != nil {
			app.Company = strings.TrimSpace(*input.Company)
		}

		if input.Position != nil {
			app.Position = strings.TrimSpace(*input.Position)
		}

		if input.VacancyURL != nil {
			app.VacancyURL = strings.TrimSpace(*input.VacancyURL)
		}

		if input.SalaryMin != nil {
			app.SalaryMin = input.SalaryMin
		}

		if input.SalaryMax != nil {
			app.SalaryMax = input.SalaryMax
		}

		if input.Status != nil {
			app.Status = *input.Status
		}

		return validateApplication(
			app.Company,
			app.Position,
			app.SalaryMin,
			app.SalaryMax,
			app.Status,
		)
	})
}

func (s *ApplicationService) Delete(ctx context.Context, userID, id int64) error {
	return s.repo.Delete(ctx, userID, id)
}

func validateApplication(
	company string,
	position string,
	salaryMin *int,
	salaryMax *int,
	status model.ApplicationStatus,
) error {
	if company == "" {
		return fmt.Errorf("%w: company is required", model.ErrInvalidInput)
	}

	if position == "" {
		return fmt.Errorf("%w: position is required", model.ErrInvalidInput)
	}

	if !status.IsValid() {
		return fmt.Errorf("%w: invalid status %q", model.ErrInvalidInput, status)
	}

	if salaryMin != nil && *salaryMin < 0 {
		return fmt.Errorf("%w: salary_min must be non-negative", model.ErrInvalidInput)
	}

	if salaryMax != nil && *salaryMax < 0 {
		return fmt.Errorf("%w: salary_max must be non-negative", model.ErrInvalidInput)
	}

	if salaryMin != nil && salaryMax != nil && *salaryMax < *salaryMin {
		return fmt.Errorf("%w: salary_max must be greater than or equal to salary_min", model.ErrInvalidInput)
	}

	return nil
}
