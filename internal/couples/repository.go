package couples

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

var ErrNotFound = errors.New("not found")

type Couple struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}
type Member struct {
	ID          int64     `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	JoinedAt    time.Time `json:"joined_at"`
}
type Invite struct {
	ID        int64     `json:"id"`
	CoupleID  int64     `json:"couple_id"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func norm(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func (r *Repository) CreateCoupleWithMember(ctx context.Context, userID int64) (Couple, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Couple{}, err
	}
	defer tx.Rollback()
	row := tx.QueryRowContext(ctx, `INSERT INTO couples DEFAULT VALUES RETURNING id, created_at`)
	var c Couple
	if err := row.Scan(&c.ID, &c.CreatedAt); err != nil {
		return Couple{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO couple_members (couple_id, user_id, role) VALUES ($1, $2, 'member')`, c.ID, userID); err != nil {
		return Couple{}, err
	}
	return c, tx.Commit()
}

func (r *Repository) GetCoupleForUser(ctx context.Context, userID int64) (Couple, error) {
	row := r.db.QueryRowContext(ctx, `SELECT couples.id, couples.created_at FROM couples JOIN couple_members ON couple_members.couple_id = couples.id WHERE couple_members.user_id = $1`, userID)
	var c Couple
	if err := row.Scan(&c.ID, &c.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Couple{}, ErrNotFound
		}
		return Couple{}, err
	}
	return c, nil
}

func (r *Repository) CountMembers(ctx context.Context, coupleID int64) (int, error) {
	row := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM couple_members WHERE couple_id = $1`, coupleID)
	var n int
	err := row.Scan(&n)
	return n, err
}

func (r *Repository) ListMembers(ctx context.Context, coupleID int64) ([]Member, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT users.id, users.email, users.display_name, couple_members.role, couple_members.joined_at FROM couple_members JOIN users ON users.id = couple_members.user_id WHERE couple_members.couple_id = $1 ORDER BY couple_members.joined_at`, coupleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Member
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.Email, &m.DisplayName, &m.Role, &m.JoinedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *Repository) CreateInvite(ctx context.Context, coupleID int64, email, token string, expiresAt time.Time) (Invite, error) {
	row := r.db.QueryRowContext(ctx, `INSERT INTO couple_invites (couple_id, email, token, expires_at) VALUES ($1, $2, $3, $4) RETURNING id, couple_id, email, token, expires_at, created_at`, coupleID, norm(email), token, expiresAt)
	var i Invite
	if err := row.Scan(&i.ID, &i.CoupleID, &i.Email, &i.Token, &i.ExpiresAt, &i.CreatedAt); err != nil {
		return Invite{}, err
	}
	return i, nil
}

func (r *Repository) GetActiveInvite(ctx context.Context, coupleID int64) (Invite, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, couple_id, email, token, expires_at, created_at FROM couple_invites WHERE couple_id = $1 AND accepted_at IS NULL AND expires_at > CURRENT_TIMESTAMP ORDER BY created_at DESC LIMIT 1`, coupleID)
	var i Invite
	if err := row.Scan(&i.ID, &i.CoupleID, &i.Email, &i.Token, &i.ExpiresAt, &i.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Invite{}, ErrNotFound
		}
		return Invite{}, err
	}
	return i, nil
}

func (r *Repository) DeleteCouple(ctx context.Context, coupleID int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM couples WHERE id = $1`, coupleID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) AcceptInvite(ctx context.Context, token string, userID int64, userEmail string) (Couple, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Couple{}, err
	}
	defer tx.Rollback()
	row := tx.QueryRowContext(ctx, `SELECT couple_id FROM couple_invites WHERE token = $1 AND email = $2 AND accepted_at IS NULL AND expires_at > CURRENT_TIMESTAMP`, token, norm(userEmail))
	var coupleID int64
	if err := row.Scan(&coupleID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Couple{}, ErrNotFound
		}
		return Couple{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO couple_members (couple_id, user_id, role) VALUES ($1, $2, 'member')`, coupleID, userID); err != nil {
		return Couple{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE couple_invites SET accepted_at = CURRENT_TIMESTAMP WHERE token = $1`, token); err != nil {
		return Couple{}, err
	}
	row = tx.QueryRowContext(ctx, `SELECT id, created_at FROM couples WHERE id = $1`, coupleID)
	var c Couple
	if err := row.Scan(&c.ID, &c.CreatedAt); err != nil {
		return Couple{}, err
	}
	return c, tx.Commit()
}
