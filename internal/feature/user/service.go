package user

import (
	"context"
	"fmt"
	"strings"
)

// Service — бизнес-логика фичи. Здесь валидация и правила,
// которые не зависят ни от HTTP, ни от конкретной БД.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (User, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))

	if in.Name == "" {
		return User{}, fmt.Errorf("%w: имя обязательно", ErrValidation)
	}
	if !strings.Contains(in.Email, "@") {
		return User{}, fmt.Errorf("%w: некорректный email", ErrValidation)
	}

	return s.repo.Create(ctx, in)
}

func (s *Service) Get(ctx context.Context, id int64) (User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}
