package auth

import "context"

type User struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Password string `json:"-"` // Hash password
	Name     string `json:"name"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*User, error)
}

type Usecase interface {
	Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error)
}
