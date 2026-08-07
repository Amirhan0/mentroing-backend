package domain

import (
	"github.com/google/uuid"
	"time"
)

// === ROLE ENUM ===
type Role int

const (
	RoleUnknown Role = iota
	RoleUser
	RoleModerator
	RoleAdmin
)

func NewRole(r string) Role {
	switch r {
	case "user":
		return RoleUser
	case "moderator":
		return RoleModerator
	case "admin":
		return RoleAdmin
	default:
		return RoleUnknown
	}
}

func (r Role) String() string {
	switch r {
	case RoleUser:
		return "user"
	case RoleModerator:
		return "moderator"
	case RoleAdmin:
		return "admin"
	default:
		return "unknown"
	}
}

// === STATUS ENUM ===
type Status int

const (
	StatusUnknown Status = iota
	StatusPending
	StatusActive
	StatusBanned
	StatusDeleted
)

func NewStatus(s string) Status {
	switch s {
	case "pending":
		return StatusPending
	case "active":
		return StatusActive
	case "banned":
		return StatusBanned
	case "deleted":
		return StatusDeleted
	default:
		return StatusUnknown
	}
}

func (s Status) String() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusActive:
		return "active"
	case StatusBanned:
		return "banned"
	case StatusDeleted:
		return "deleted"
	default:
		return "unknown"
	}
}

// === DOMAIN ENTITY ===
type User struct {
	ID           uuid.UUID
	Phone        string
	Email        string
	PasswordHash string
	Name         string
	AvatarUrl    string
	Role         Role
	Verified     bool
	Status       Status
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    time.Time
}

// === PUBLIC PROJECTION FOR FRONTEND ===
type UserInfo struct {
	ID        string    `json:"id"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	AvatarUrl string    `json:"avatar_url"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

func NewUser(phone, email, passwordHash, name string) User {
	return User{
		ID:           uuid.New(),
		Phone:        phone,
		Email:        email,
		PasswordHash: passwordHash,
		Name:         name,
		Role:         RoleUser,
		Status:       StatusPending,
		CreatedAt:    time.Now().UTC(),
	}
}

func NewUserInfo(user User) UserInfo {
	return UserInfo{
		ID:        user.ID.String(),
		Phone:     user.Phone,
		Email:     user.Email,
		Name:      user.Name,
		AvatarUrl: user.AvatarUrl,
		Role:      user.Role.String(),
		CreatedAt: user.CreatedAt,
	}
}

func (u User) IsDeleted() bool {
	return !u.DeletedAt.IsZero()
}
