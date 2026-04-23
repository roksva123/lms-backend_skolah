package repository

import (
	"lms-backend/internal/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(user *model.User) error
	FindByID(id uuid.UUID) (*model.User, error)
	FindByEmail(email string) (*model.User, error)
	Update(user *model.User) error
	Delete(id uuid.UUID) error
	FindAll(search string, page, limit int) ([]model.User, int64, error)
	FindByRole(role model.Role, page, limit int) ([]model.User, int64, error)
	UpdateStatus(id uuid.UUID, status model.UserStatus) error
	UpdateRole(id uuid.UUID, role model.Role) error
	FindByResetToken(token string) (*model.User, error)
	SaveRefreshToken(token *model.RefreshToken) error
	FindRefreshToken(token string) (*model.RefreshToken, error)
	DeleteRefreshToken(token string) error
	DeleteExpiredRefreshTokens() error
}

type userRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db}
}

func (r *userRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) FindByID(id uuid.UUID) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, "id = ?", id).Error
	return &user, err
}

func (r *userRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, "email = ?", email).Error
	return &user, err
}

func (r *userRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

func (r *userRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.User{}, "id = ?", id).Error
}

func (r *userRepository) FindAll(search string, page, limit int) ([]model.User, int64, error) {
	var users []model.User
	var total int64
	q := r.db.Model(&model.User{})
	if search != "" {
		q = q.Where("name ILIKE ? OR email ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	q.Count(&total)
	err := q.Offset((page - 1) * limit).Limit(limit).Find(&users).Error
	return users, total, err
}

func (r *userRepository) FindByRole(role model.Role, page, limit int) ([]model.User, int64, error) {
	var users []model.User
	var total int64
	r.db.Model(&model.User{}).Where("role = ?", role).Count(&total)
	err := r.db.Where("role = ?", role).Offset((page - 1) * limit).Limit(limit).Find(&users).Error
	return users, total, err
}

func (r *userRepository) UpdateStatus(id uuid.UUID, status model.UserStatus) error {
	return r.db.Model(&model.User{}).Where("id = ?", id).Update("status", status).Error
}

func (r *userRepository) UpdateRole(id uuid.UUID, role model.Role) error {
	return r.db.Model(&model.User{}).Where("id = ?", id).Update("role", role).Error
}

func (r *userRepository) FindByResetToken(token string) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, "reset_token = ? AND reset_token_exp > ?", token, time.Now()).Error
	return &user, err
}

func (r *userRepository) SaveRefreshToken(token *model.RefreshToken) error {
	return r.db.Create(token).Error
}

func (r *userRepository) FindRefreshToken(token string) (*model.RefreshToken, error) {
	var t model.RefreshToken
	err := r.db.First(&t, "token = ? AND expires_at > ?", token, time.Now()).Error
	return &t, err
}

func (r *userRepository) DeleteRefreshToken(token string) error {
	return r.db.Delete(&model.RefreshToken{}, "token = ?", token).Error
}

func (r *userRepository) DeleteExpiredRefreshTokens() error {
	return r.db.Delete(&model.RefreshToken{}, "expires_at < ?", time.Now()).Error
}
