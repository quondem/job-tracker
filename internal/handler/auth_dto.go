package handler

import (
	"time"

	"github.com/quondem/job-tracker/internal/model"
)

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r registerRequest) toModel() model.RegisterInput {
	return model.RegisterInput{
		Email:    r.Email,
		Password: r.Password,
	}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r loginRequest) toModel() model.LoginInput {
	return model.LoginInput{
		Email:    r.Email,
		Password: r.Password,
	}
}

type userResponse struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func toUserResponse(u model.User) userResponse {
	return userResponse{
		ID:        u.ID,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
	}
}

type loginResponse struct {
	Token string `json:"token"`
}
