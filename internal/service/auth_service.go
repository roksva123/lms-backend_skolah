package service

import (
	"errors"
	"fmt"
	"lms-backend/config"
	"lms-backend/internal/model"
	"lms-backend/internal/repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AuthService interface {
	Register(req RegisterRequest) (*model.User, error)
	Login(email, password string) (*AuthTokens, error)
	RefreshToken(refreshToken string) (*AuthTokens, error)
	Logout(refreshToken string) error
	ForgotPassword(email string) error
	ResetPassword(token, newPassword string) error
	ChangePassword(userID uuid.UUID, old, new string) error
}

type RegisterRequest struct {
	Name     string     `json:"name" binding:"required"`
	Email    string     `json:"email" binding:"required,email"`
	Password string     `json:"password" binding:"required,min=6"`
	Role     model.Role `json:"role"`
}

type AuthTokens struct {
	AccessToken  string     `json:"access_token"`
	RefreshToken string     `json:"refresh_token"`
	ExpiresAt    time.Time  `json:"expires_at"`
	User         *model.User `json:"user"`
}

type authService struct {
	userRepo repository.UserRepository
	cfg      *config.Config
}

func NewAuthService(userRepo repository.UserRepository, cfg *config.Config) AuthService {
	return &authService{userRepo, cfg}
}

func (s *authService) Register(req RegisterRequest) (*model.User, error) {
	existing, _ := s.userRepo.FindByEmail(req.Email)
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	role := req.Role
	if role == "" {
		role = model.RoleStudent
	}

	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		Role:     role,
		Status:   model.UserStatusActive,
	}

	if err := user.HashPassword(); err != nil {
		return nil, err
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *authService) Login(email, password string) (*AuthTokens, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}
	if !user.CheckPassword(password) {
		return nil, errors.New("invalid email or password")
	}
	if user.Status == model.UserStatusInactive {
		return nil, errors.New("account is inactive")
	}

	return s.generateTokens(user)
}

func (s *authService) RefreshToken(refreshToken string) (*AuthTokens, error) {
	storedToken, err := s.userRepo.FindRefreshToken(refreshToken)
	if err != nil {
		return nil, errors.New("invalid or expired refresh token")
	}

	user, err := s.userRepo.FindByID(storedToken.UserID)
	if err != nil {
		return nil, err
	}

	// Delete old token
	s.userRepo.DeleteRefreshToken(refreshToken)

	return s.generateTokens(user)
}

func (s *authService) Logout(refreshToken string) error {
	return s.userRepo.DeleteRefreshToken(refreshToken)
}

func (s *authService) ForgotPassword(email string) error {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		// Don't reveal whether email exists
		return nil
	}

	token := fmt.Sprintf("%s-%d", uuid.NewString(), time.Now().Unix())
	exp := time.Now().Add(1 * time.Hour)
	user.ResetToken = token
	user.ResetTokenExp = &exp

	if err := s.userRepo.Update(user); err != nil {
		return err
	}

	// TODO: send email with reset link
	// For now just log it
	fmt.Printf("Password reset token for %s: %s\n", email, token)
	return nil
}

func (s *authService) ResetPassword(token, newPassword string) error {
	user, err := s.userRepo.FindByResetToken(token)
	if err != nil {
		return errors.New("invalid or expired reset token")
	}

	user.Password = newPassword
	if err := user.HashPassword(); err != nil {
		return err
	}
	user.ResetToken = ""
	user.ResetTokenExp = nil

	return s.userRepo.Update(user)
}

func (s *authService) ChangePassword(userID uuid.UUID, old, new string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return errors.New("user not found")
	}
	if !user.CheckPassword(old) {
		return errors.New("current password is incorrect")
	}
	user.Password = new
	if err := user.HashPassword(); err != nil {
		return err
	}
	return s.userRepo.Update(user)
}

func (s *authService) generateTokens(user *model.User) (*AuthTokens, error) {
	accessClaims := jwt.MapClaims{
		"user_id": user.ID.String(),
		"email":   user.Email,
		"role":    string(user.Role),
		"exp":     time.Now().Add(s.cfg.JWTAccessExp).Unix(),
	}
	accessJWT := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessToken, err := accessJWT.SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return nil, err
	}

	refreshToken := uuid.NewString()
	exp := time.Now().Add(s.cfg.JWTRefreshExp)

	rt := &model.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: exp,
	}
	if err := s.userRepo.SaveRefreshToken(rt); err != nil {
		return nil, err
	}

	return &AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(s.cfg.JWTAccessExp),
		User:         user,
	}, nil
}
