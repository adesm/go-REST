package usecase

import (
	"context"
	"time"

	"rest-api/internal/modules/auth"
	"rest-api/internal/pkg/errors"
	"rest-api/internal/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
)

type authUsecase struct {
	repo      auth.UserRepository
	jwtSecret string
}

func NewAuthUsecase(repo auth.UserRepository, jwtSecret string) auth.Usecase {
	return &authUsecase{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (u *authUsecase) Login(ctx context.Context, req *auth.LoginRequest) (*auth.LoginResponse, error) {
	// 1. Fetch user from DB
	user, err := u.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.NewInternalError(err)
	}

	// 2. If user not found, or password doesn't match
	if user == nil {
		return nil, errors.NewUnauthorizedError("Invalid email or password")
	}

	// 3. Verify password hash
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, errors.NewUnauthorizedError("Invalid email or password")
	}

	// 4. Generate JWT token
	token, err := jwt.GenerateToken(user.ID, user.Email, u.jwtSecret, 24*time.Hour)
	if err != nil {
		return nil, errors.NewInternalError(err)
	}

	return &auth.LoginResponse{
		Token: token,
	}, nil
}
