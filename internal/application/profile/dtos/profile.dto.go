package dtos

import (
	"recova/internal/domain/merchant"
	"time"
)

type ProfileResponse struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	IsActive   bool      `json:"is_active"`
	IsVerified bool      `json:"is_verified"`
	CreatedAt  time.Time `json:"created_at"`
}

type UpdateProfileRequest struct {
	Name  string `json:"name" binding:"required,min=2,max=100"`
	Email string `json:"email" binding:"required,email"`
}

func NewProfileResponse(m *merchant.Merchant) *ProfileResponse {
	return &ProfileResponse{ID: m.ID, Name: m.Name, Email: m.Email, IsActive: m.IsActive, IsVerified: m.IsVerified, CreatedAt: m.CreatedAt}
}
