package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"

	"user-profile-service/internal/config"
	"user-profile-service/internal/dto"
	"user-profile-service/internal/models"
	"user-profile-service/internal/repository"
)

type AuthService struct {
	userRepo    *repository.UserRepository
	redisClient *redis.Client
	jwtConfig   config.JWTConfig
}

func NewAuthService(userRepo *repository.UserRepository, redisClient *redis.Client, jwtConfig config.JWTConfig) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		redisClient: redisClient,
		jwtConfig:   jwtConfig,
	}
}

func (s *AuthService) Register(req *dto.RegisterRequest) (*dto.AuthResponse, error) {
	existingUser, err := s.userRepo.GetUserByEmail(req.Email)
	if err == nil && existingUser != nil {
		return nil, errors.New("пользователь с таким email уже существует")
	}

	user := &models.User{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	if err := s.userRepo.CreateUser(user); err != nil {
		return nil, fmt.Errorf("ошибка создания пользователя: %v", err)
	}

	accessToken, refreshToken, err := s.generateTokens(user.ID)
	if err != nil {
		return nil, fmt.Errorf("ошибка генерации токенов: %v", err)
	}

	if err := s.storeRefreshToken(user.ID, refreshToken); err != nil {
		return nil, fmt.Errorf("ошибка сохранения токена: %v", err)
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         *user,
	}, nil
}

func (s *AuthService) Login(req *dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.userRepo.GetUserByEmail(req.Email)
	if err != nil {
		return nil, errors.New("неверный email или пароль")
	}

	if err := s.userRepo.VerifyPassword(user.Password, req.Password); err != nil {
		return nil, errors.New("неверный email или пароль")
	}

	accessToken, refreshToken, err := s.generateTokens(user.ID)
	if err != nil {
		return nil, fmt.Errorf("ошибка генерации токенов: %v", err)
	}

	if err := s.storeRefreshToken(user.ID, refreshToken); err != nil {
		return nil, fmt.Errorf("ошибка сохранения токена: %v", err)
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         *user,
	}, nil
}

func (s *AuthService) RefreshToken(refreshToken string) (*dto.AuthResponse, error) {
	claims, err := s.parseToken(refreshToken)
	if err != nil {
		return nil, errors.New("недействительный refresh token")
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		return nil, errors.New("недействительный refresh token")
	}

	ctx := context.Background()
	exists, err := s.redisClient.Exists(ctx, fmt.Sprintf("refresh_token:%d", int(userID))).Result()
	if err != nil || exists == 0 {
		return nil, errors.New("refresh token не найден")
	}

	user, err := s.userRepo.GetUserByID(int(userID))
	if err != nil {
		return nil, errors.New("пользователь не найден")
	}

	accessToken, newRefreshToken, err := s.generateTokens(user.ID)
	if err != nil {
		return nil, fmt.Errorf("ошибка генерации токенов: %v", err)
	}

	if err := s.storeRefreshToken(user.ID, newRefreshToken); err != nil {
		return nil, fmt.Errorf("ошибка сохранения токена: %v", err)
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		User:         *user,
	}, nil
}

func (s *AuthService) Logout(userID int) error {
	ctx := context.Background()
	return s.redisClient.Del(ctx, fmt.Sprintf("refresh_token:%d", userID)).Err()
}

func (s *AuthService) ValidateToken(tokenString string) (int, error) {
	claims, err := s.parseToken(tokenString)
	if err != nil {
		return 0, err
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		return 0, errors.New("недействительный токен")
	}

	return int(userID), nil
}

func (s *AuthService) generateTokens(userID int) (string, string, error) {
	accessClaims := jwt.MapClaims{
		"user_id": userID,
		"type":    "access",
		"exp":     time.Now().Add(time.Duration(s.jwtConfig.AccessTokenTTL) * time.Minute).Unix(),
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString([]byte(s.jwtConfig.Secret))
	if err != nil {
		return "", "", err
	}

	refreshClaims := jwt.MapClaims{
		"user_id": userID,
		"type":    "refresh",
		"exp":     time.Now().Add(time.Duration(s.jwtConfig.RefreshTokenTTL) * 24 * time.Hour).Unix(),
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(s.jwtConfig.Secret))
	if err != nil {
		return "", "", err
	}

	return accessTokenString, refreshTokenString, nil
}

func (s *AuthService) parseToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("неожиданный метод подписи: %v", token.Header["alg"])
		}
		return []byte(s.jwtConfig.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("недействительный токен")
}

func (s *AuthService) storeRefreshToken(userID int, refreshToken string) error {
	ctx := context.Background()
	key := fmt.Sprintf("refresh_token:%d", userID)
	expiration := time.Duration(s.jwtConfig.RefreshTokenTTL) * 24 * time.Hour
	return s.redisClient.Set(ctx, key, refreshToken, expiration).Err()
}
