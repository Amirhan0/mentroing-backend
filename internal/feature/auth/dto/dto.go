package dto

import (
	"strings"
	"time"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/domain"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/validation"
)

type RegisterInput struct {
	Phone    string `json:"phone" validate:"required,e164"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72,password"`
	Name     string `json:"name" validate:"required,min=3,max=64"`
}

func (i RegisterInput) Sanitize() {
	i.Email = strings.TrimSpace(strings.ToLower(i.Email))
	i.Password = strings.TrimSpace(i.Password)
}

func (i RegisterInput) Validate() error {
	return validation.Validate(i)
}

type RegisterOutput struct {
	User domain.UserInfo `json:"user"`
}

type LoginInput struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8,max=72,password"`
	UserAgent string `json:"-"` // Заполняется хендлером из r.UserAgent()
	UserIP    string `json:"-"` // Заполняется хендлером из r.RemoteAddr
}

func (i LoginInput) Sanitize() {
	i.Email = strings.TrimSpace(strings.ToLower(i.Email))
	i.Password = strings.TrimSpace(i.Password)
}

func (i LoginInput) Validate() error {
	return validation.Validate(i)
}

type RefreshInput struct {
	RefreshToken string `json:"-"`
	UserAgent    string `json:"-"`
	UserIP       string `json:"-"`
}

type AuthOutput struct {
	AccessToken string          `json:"access_token"`
	TokenType   string          `json:"token_type"` // "Bearer"
	ExpiresIn   int             `json:"expires_in"` // В секундах
	User        domain.UserInfo `json:"user"`
}

func NewAuthOutput(accessToken string, expiresTTL time.Duration, user domain.User) AuthOutput {
	return AuthOutput{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(expiresTTL.Seconds()),
		User:        domain.NewUserInfo(user),
	}
}
