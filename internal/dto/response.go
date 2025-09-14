package dto

import (
	"time"
	"user-profile-service/internal/models"
)

type AuthResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	User         models.User `json:"user"`
}

type ProfileUpdateRequest struct {
	Phone     string     `json:"phone"`
	Address   string     `json:"address"`
	City      string     `json:"city"`
	Country   string     `json:"country"`
	BirthDate *time.Time `json:"birth_date"`
	Bio       string     `json:"bio"`
}

type ProfileResponse struct {
	User    models.User        `json:"user"`
	Profile models.UserProfile `json:"profile"`
}
