// Service holds the business rules. It defines the operations that can be performed on users, such as registration and authentication.

package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"go.mongodb.org/mongo-driver/mongo"

	"github.com/Abhi52811/learning-go/GOLANG_AUTH/internal/auth"
)

type Service struct {
	repo      *Repo
	jwtSecret string
}

func NewService(repo *Repo, jwtSecret string) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret}
}

type RegisterInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResult struct {
	Token string     `json:"token"`
	User  PublicUser `json:"user"`
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	pass := strings.TrimSpace(input.Password)

	if email == "" {
		return AuthResult{}, errors.New("email is required")
	}
	if pass == "" {
		return AuthResult{}, errors.New("password is required")
	}

	if len(pass) < 6 {
		return AuthResult{}, errors.New("password must be at least 6 characters long")
	}

	_, err := s.repo.FindByEmail(ctx, email)
	if err == nil {
		return AuthResult{}, errors.New("email already exists")
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return AuthResult{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, fmt.Errorf("failed to hash password: %w", err)
	}
	now := time.Now().UTC()
	u := User{
		Email:        email,
		PasswordHash: string(hash),
		Role:         "user", // Default role for new users
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	createdUser, err := s.Create(ctx, u)
	if err != nil {
		return AuthResult{}, fmt.Errorf("failed to register user: %w", err)
	}

	token, err := auth.CreateToken(s.jwtSecret, createdUser.ID.Hex(), createdUser.Role)
	if err != nil {
		return AuthResult{}, fmt.Errorf("failed to create token: %w", err)
	}
	return AuthResult{
		Token: token,
		User:  ToPublic(createdUser),
	}, nil
}

func (s *Service) FindByEmail(ctx context.Context, email string) (User, error) {
	u, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return User{}, fmt.Errorf("failed to find user by email: %w", err)
	}
	return u, nil
}

func (s *Service) Create(ctx context.Context, u User) (User, error) {
	createdUser, err := s.repo.Create(ctx, u)
	if err != nil {
		return User{}, fmt.Errorf("failed to create user: %w", err)
	}
	return createdUser, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	pass := strings.TrimSpace(input.Password)

	if email == "" {
		return AuthResult{}, errors.New("email is required")
	}
	if pass == "" {
		return AuthResult{}, errors.New("password is required")
	}

	u, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return AuthResult{}, errors.New("invalid email or password")
		}
		return AuthResult{}, fmt.Errorf("failed to find user by email: %w", err)
	}

	if len(pass) < 6 {
		return AuthResult{}, errors.New("password must be at least 6 characters")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(pass)); err != nil {
		return AuthResult{}, errors.New("invalid email or password")
	}

	token, err := auth.CreateToken(s.jwtSecret, u.ID.Hex(), u.Role)
	if err != nil {
		return AuthResult{}, fmt.Errorf("failed to create token: %w", err)
	}

	return AuthResult{
		Token: token,
		User:  ToPublic(u),
	}, nil
}
