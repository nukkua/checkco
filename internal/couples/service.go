package couples

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"strings"
	"time"
)

var (
	ErrAlreadyInCouple = errors.New("already in couple")
	ErrCoupleFull      = errors.New("couple full")
	ErrInvalidInput    = errors.New("invalid input")
	ErrInviteNotFound  = errors.New("invite not found")
	ErrInviteEmail     = errors.New("invite email failed")
)

type InviteMailer interface {
	SendInvite(ctx context.Context, to, inviteURL string) error
}

type Service struct {
	repo          *Repository
	inviteMailer  InviteMailer
	inviteBaseURL string
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) WithInviteEmail(mailer InviteMailer, baseURL string) *Service {
	s.inviteMailer = mailer
	s.inviteBaseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return s
}

func (s *Service) CreateCouple(ctx context.Context, userID int64) (Couple, error) {
	if _, err := s.repo.GetCoupleForUser(ctx, userID); err == nil {
		return Couple{}, ErrAlreadyInCouple
	} else if !errors.Is(err, ErrNotFound) {
		return Couple{}, err
	}
	return s.repo.CreateCoupleWithMember(ctx, userID)
}

func (s *Service) MyCouple(ctx context.Context, userID int64) (Couple, []Member, error) {
	c, err := s.repo.GetCoupleForUser(ctx, userID)
	if err != nil {
		return Couple{}, nil, err
	}
	members, err := s.repo.ListMembers(ctx, c.ID)
	if err != nil {
		return Couple{}, nil, err
	}
	return c, members, nil
}

func (s *Service) ActiveInvite(ctx context.Context, userID int64) (Invite, error) {
	c, err := s.repo.GetCoupleForUser(ctx, userID)
	if err != nil {
		return Invite{}, err
	}
	invite, err := s.repo.GetActiveInvite(ctx, c.ID)
	if errors.Is(err, ErrNotFound) {
		return Invite{}, ErrInviteNotFound
	}
	return invite, err
}

func (s *Service) DeleteCouple(ctx context.Context, userID int64) error {
	c, err := s.repo.GetCoupleForUser(ctx, userID)
	if err != nil {
		return err
	}
	return s.repo.DeleteCouple(ctx, c.ID)
}

func (s *Service) Invite(ctx context.Context, userID int64, email string) (Invite, error) {
	if strings.TrimSpace(email) == "" {
		return Invite{}, ErrInvalidInput
	}
	c, err := s.repo.GetCoupleForUser(ctx, userID)
	if err != nil {
		return Invite{}, err
	}
	n, err := s.repo.CountMembers(ctx, c.ID)
	if err != nil {
		return Invite{}, err
	}
	if n >= 2 {
		return Invite{}, ErrCoupleFull
	}
	token, err := randomHex(32)
	if err != nil {
		return Invite{}, err
	}
	invite, err := s.repo.CreateInvite(ctx, c.ID, email, token, time.Now().UTC().Add(7*24*time.Hour))
	if err != nil {
		return Invite{}, err
	}
	if s.inviteMailer != nil && s.inviteBaseURL != "" {
		inviteURL := s.inviteBaseURL + "/signup?invite=" + invite.Token
		if err := s.inviteMailer.SendInvite(ctx, invite.Email, inviteURL); err != nil {
			log.Printf("invite email failed for invite_id=%d email=%s: %v", invite.ID, invite.Email, err)
			return Invite{}, ErrInviteEmail
		}
	}
	return invite, nil
}

func (s *Service) Join(ctx context.Context, userID int64, userEmail, token string) (Couple, error) {
	if strings.TrimSpace(token) == "" {
		return Couple{}, ErrInvalidInput
	}
	if _, err := s.repo.GetCoupleForUser(ctx, userID); err == nil {
		return Couple{}, ErrAlreadyInCouple
	} else if !errors.Is(err, ErrNotFound) {
		return Couple{}, err
	}
	c, err := s.repo.AcceptInvite(ctx, token, userID, userEmail)
	if errors.Is(err, ErrNotFound) {
		return Couple{}, ErrInviteNotFound
	}
	return c, err
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
