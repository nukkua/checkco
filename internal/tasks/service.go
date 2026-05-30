package tasks

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrForbidden    = errors.New("forbidden")
)

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

type CreateInput struct {
	Title, Description, Period  string
	PriceCents, CompletionLimit int64
}

func (s *Service) Create(ctx context.Context, userID int64, in CreateInput) (Task, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || !validPeriod(in.Period) || in.PriceCents < 0 {
		return Task{}, ErrInvalidInput
	}
	if in.CompletionLimit <= 0 {
		in.CompletionLimit = 1
	}
	coupleID, err := s.repo.CoupleIDForUser(ctx, userID)
	if err != nil {
		return Task{}, err
	}
	instances := buildInstances(in.Period, time.Now().UTC())
	return s.repo.Create(ctx, Task{CoupleID: coupleID, CreatorUserID: userID, Title: in.Title, Description: strings.TrimSpace(in.Description), Period: in.Period, PriceCents: in.PriceCents, CompletionLimit: in.CompletionLimit}, instances)
}

func (s *Service) List(ctx context.Context, userID int64, period string) ([]TaskState, error) {
	if period != "" && !validPeriod(period) {
		return nil, ErrInvalidInput
	}
	coupleID, err := s.repo.CoupleIDForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.repo.List(ctx, coupleID, period)
}

func (s *Service) SetDone(ctx context.Context, userID, taskID, instanceID int64, done bool) error {
	return s.set(ctx, userID, taskID, instanceID, done, true)
}
func (s *Service) SetPaid(ctx context.Context, userID, taskID, instanceID int64, paid bool) error {
	return s.set(ctx, userID, taskID, instanceID, paid, false)
}
func (s *Service) set(ctx context.Context, userID, taskID, instanceID int64, val bool, done bool) error {
	t, err := s.repo.Get(ctx, taskID)
	if err != nil {
		return err
	}
	coupleID, err := s.repo.CoupleIDForUser(ctx, userID)
	if err != nil {
		return err
	}
	if t.CoupleID != coupleID {
		return ErrNotFound
	}
	if t.CreatorUserID != userID {
		return ErrForbidden
	}
	if done {
		return s.repo.SetDone(ctx, taskID, instanceID, val)
	}
	return s.repo.SetPaid(ctx, taskID, instanceID, val)
}

func (s *Service) AddAttachment(ctx context.Context, userID, taskID int64, name, path, ctype string, size int64) (Attachment, error) {
	t, err := s.repo.Get(ctx, taskID)
	if err != nil {
		return Attachment{}, err
	}
	coupleID, err := s.repo.CoupleIDForUser(ctx, userID)
	if err != nil {
		return Attachment{}, err
	}
	if t.CoupleID != coupleID {
		return Attachment{}, ErrNotFound
	}
	return s.repo.AddAttachment(ctx, Attachment{TaskID: taskID, UploadedByUserID: userID, OriginalName: name, StoredPath: path, ContentType: ctype, SizeBytes: size})
}

func validPeriod(p string) bool { return p == "daily" || p == "weekly" || p == "monthly" }

func buildInstances(period string, now time.Time) []Instance {
	start := dateOnly(now)
	end := time.Date(now.Year(), 12, 31, 0, 0, 0, 0, time.UTC)
	var out []Instance
	for d := start; !d.After(end); {
		out = append(out, Instance{PeriodKey: key(period, d), DueDate: d.Format("2006-01-02")})
		switch period {
		case "daily":
			d = d.AddDate(0, 0, 1)
		case "weekly":
			d = d.AddDate(0, 0, 7)
		case "monthly":
			d = d.AddDate(0, 1, 0)
		}
	}
	return out
}
func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
func key(period string, d time.Time) string {
	switch period {
	case "daily":
		return d.Format("2006-01-02")
	case "weekly":
		y, w := d.ISOWeek()
		return fmt.Sprintf("%04d-W%02d", y, w)
	default:
		return d.Format("2006-01")
	}
}
