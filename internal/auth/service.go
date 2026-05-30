package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type Service struct {
	repo       *Repository
	sessionTTL time.Duration
}

func NewService(repo *Repository, sessionTTL time.Duration) *Service {
	return &Service{repo: repo, sessionTTL: sessionTTL}
}

type AuthResult struct {
	User      User      `json:"user"`
	SessionID string    `json:"-"`
	ExpiresAt time.Time `json:"-"`
}

func (s *Service) Signup(ctx context.Context, email, password, displayName string) (AuthResult, error) {
	if strings.TrimSpace(email) == "" || len(password) < 8 || strings.TrimSpace(displayName) == "" {
		return AuthResult{}, ErrInvalidInput
	}
	hash, err := HashPassword(password)
	if err != nil {
		return AuthResult{}, err
	}
	u, err := s.repo.CreateUser(ctx, email, hash, displayName)
	if err != nil {
		return AuthResult{}, err
	}
	return s.newSession(ctx, u)
}

func (s *Service) Login(ctx context.Context, email, password string) (AuthResult, error) {
	u, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}
	if !CheckPassword(u.PasswordHash, password) {
		return AuthResult{}, ErrInvalidCredentials
	}
	return s.newSession(ctx, u)
}

func (s *Service) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return nil
	}
	return s.repo.DeleteSession(ctx, sessionID)
}

func (s *Service) UserBySession(ctx context.Context, sessionID string) (User, error) {
	if sessionID == "" {
		return User{}, ErrNotFound
	}
	return s.repo.GetUserBySession(ctx, sessionID)
}

func (s *Service) newSession(ctx context.Context, u User) (AuthResult, error) {
	id, err := randomToken(32)
	if err != nil {
		return AuthResult{}, err
	}
	expiresAt := time.Now().UTC().Add(s.sessionTTL)
	if err := s.repo.CreateSession(ctx, id, u.ID, expiresAt); err != nil {
		return AuthResult{}, err
	}
	return AuthResult{User: u, SessionID: id, ExpiresAt: expiresAt}, nil
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("random token: %w", err)
	}
	return hex.EncodeToString(b), nil
}
