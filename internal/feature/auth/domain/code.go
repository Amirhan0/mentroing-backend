package domain

import (
	"github.com/google/uuid"
	"time"
)

type CodeType int

const (
	CodeTypeUnknown CodeType = iota
	CodeTypeEmailVerif
	CodeTypePhoneVerif
	CodeTypePasswordReset
)

func NewCodeType(c string) CodeType {
	switch c {
	case "email verification":
		return CodeTypeEmailVerif
	case "phone verification":
		return CodeTypePhoneVerif
	case "password reset":
		return CodeTypePasswordReset
	default:
		return CodeTypeUnknown
	}
}

func (c CodeType) String() string {
	switch c {
	case CodeTypeEmailVerif:
		return "email verification"
	case CodeTypePhoneVerif:
		return "phone verification"
	case CodeTypePasswordReset:
		return "password reset"
	default:
		return "unknown"
	}
}

type VerifCode struct {
	ID        int64
	UserID    uuid.UUID
	Code      string
	Type      CodeType
	ExpiresAt time.Time
	Used      bool
	CreatedAt time.Time
}
