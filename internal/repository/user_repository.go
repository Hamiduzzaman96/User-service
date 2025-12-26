package repository

import (
	"context"
	"database/sql"

	"github.com/Hamiduzzaman96/User---Servic/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	user := &domain.User{} //empty slice created

	query := `SELECT id,name,email FROM users WHERE id = ?`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.Name, &user.Email)

	if err != nil {
		return nil, err
	}
	return user, nil
}
