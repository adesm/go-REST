package postgres

import (
	"context"
	"database/sql"
	"errors"
	"rest-api/internal/modules/auth"

	"github.com/jmoiron/sqlx"
)

type userRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) auth.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*auth.User, error) {
	query := `SELECT id, email, password, name FROM users WHERE email = $1`
	
	var u auth.User
	err := r.db.GetContext(ctx, &u, query, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Return nil, nil when user is not found
		}
		return nil, err
	}

	return &u, nil
}
