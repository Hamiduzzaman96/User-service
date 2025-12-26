package usecase

import (
	"context"

	"github.com/Hamiduzzaman96/User---Servic/internal/domain"
)

type UserRepository interface {
	GetByID(ctx context.Context, id int64) (*domain.User, error)
}

type UserUsecase struct {
	repo UserRepository
}

func NewUserUsecase(r UserRepository) *UserUsecase {
	return &UserUsecase{repo: r}
}

func (u *UserUsecase) GetUserByID(ctx context.Context, id int64) (*domain.User, error) {
	return u.repo.GetByID(ctx, id)
}
