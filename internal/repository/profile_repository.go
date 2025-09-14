package repository

import (
	"database/sql"
	"time"
	"user-profile-service/internal/models"
)

type ProfileRepository struct {
	db *sql.DB
}

func NewProfileRepository(db *sql.DB) *ProfileRepository {
	return &ProfileRepository{db: db}
}

func (r *ProfileRepository) CreateProfile(profile *models.UserProfile) error {
	query := `
		INSERT INTO user_profiles (user_id, phone, address, city, country, birth_date, bio, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id`

	err := r.db.QueryRow(
		query,
		profile.UserID,
		profile.Phone,
		profile.Address,
		profile.City,
		profile.Country,
		profile.BirthDate,
		profile.Bio,
		time.Now(),
		time.Now(),
	).Scan(&profile.ID)

	return err
}

func (r *ProfileRepository) GetProfileByUserID(userID int) (*models.UserProfile, error) {
	profile := &models.UserProfile{}
	query := `
		SELECT id, user_id, phone, address, city, country, birth_date, bio, created_at, updated_at
		FROM user_profiles
		WHERE user_id = $1`

	err := r.db.QueryRow(query, userID).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.Phone,
		&profile.Address,
		&profile.City,
		&profile.Country,
		&profile.BirthDate,
		&profile.Bio,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return profile, nil
}

func (r *ProfileRepository) UpdateProfile(profile *models.UserProfile) error {
	query := `
		UPDATE user_profiles
		SET phone = $1, address = $2, city = $3, country = $4, birth_date = $5, bio = $6, updated_at = $7
		WHERE user_id = $8`

	_, err := r.db.Exec(
		query,
		profile.Phone,
		profile.Address,
		profile.City,
		profile.Country,
		profile.BirthDate,
		profile.Bio,
		time.Now(),
		profile.UserID,
	)

	return err
}

func (r *ProfileRepository) ProfileExists(userID int) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM user_profiles WHERE user_id = $1)`
	err := r.db.QueryRow(query, userID).Scan(&exists)
	return exists, err
}
