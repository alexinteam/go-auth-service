package services

import (
	"errors"
	"fmt"

	"user-profile-service/internal/dto"
	"user-profile-service/internal/models"
	"user-profile-service/internal/repository"
)

type ProfileService struct {
	profileRepo *repository.ProfileRepository
	authService *AuthService
}

func NewProfileService(profileRepo *repository.ProfileRepository, authService *AuthService) *ProfileService {
	return &ProfileService{
		profileRepo: profileRepo,
		authService: authService,
	}
}

func (s *ProfileService) GetProfile(userID int) (*dto.ProfileResponse, error) {
	user, err := s.authService.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, errors.New("пользователь не найден")
	}

	profile, err := s.profileRepo.GetProfileByUserID(userID)
	if err != nil {
		profile = &models.UserProfile{
			UserID: userID,
		}
		if err := s.profileRepo.CreateProfile(profile); err != nil {
			return nil, fmt.Errorf("ошибка создания профиля: %v", err)
		}
	}

	return &dto.ProfileResponse{
		User:    *user,
		Profile: *profile,
	}, nil
}

func (s *ProfileService) UpdateProfile(userID int, req *dto.ProfileUpdateRequest) (*dto.ProfileResponse, error) {
	profile, err := s.profileRepo.GetProfileByUserID(userID)
	if err != nil {
		profile = &models.UserProfile{
			UserID:    userID,
			Phone:     req.Phone,
			Address:   req.Address,
			City:      req.City,
			Country:   req.Country,
			BirthDate: req.BirthDate,
			Bio:       req.Bio,
		}
		if err := s.profileRepo.CreateProfile(profile); err != nil {
			return nil, fmt.Errorf("ошибка создания профиля: %v", err)
		}
	} else {
		profile.Phone = req.Phone
		profile.Address = req.Address
		profile.City = req.City
		profile.Country = req.Country
		profile.BirthDate = req.BirthDate
		profile.Bio = req.Bio

		if err := s.profileRepo.UpdateProfile(profile); err != nil {
			return nil, fmt.Errorf("ошибка обновления профиля: %v", err)
		}
	}

	user, err := s.authService.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, errors.New("пользователь не найден")
	}

	return &dto.ProfileResponse{
		User:    *user,
		Profile: *profile,
	}, nil
}
