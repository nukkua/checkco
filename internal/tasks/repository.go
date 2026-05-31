package tasks

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

type Task struct {
	ID              int64     `json:"id"`
	CoupleID        int64     `json:"couple_id"`
	CreatorUserID   int64     `json:"creator_user_id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	Period          string    `json:"period"`
	PriceCents      int64     `json:"price_cents"`
	CompletionLimit int64     `json:"completion_limit"`
	CreatedAt       time.Time `json:"created_at"`
}

type Instance struct {
	ID        int64      `json:"id"`
	TaskID    int64      `json:"task_id"`
	PeriodKey string     `json:"period_key"`
	DueDate   string     `json:"due_date"`
	DoneAt    *time.Time `json:"done_at,omitempty"`
	PaidAt    *time.Time `json:"paid_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type TaskState struct {
	Task
	Instances []Instance `json:"instances"`
	DebtCents int64      `json:"debt_cents"`
}

type Attachment struct {
	ID               int64     `json:"id"`
	TaskID           int64     `json:"task_id"`
	UploadedByUserID int64     `json:"uploaded_by_user_id"`
	OriginalName     string    `json:"original_name"`
	StoredPath       string    `json:"stored_path"`
	ContentType      string    `json:"content_type"`
	SizeBytes        int64     `json:"size_bytes"`
	CreatedAt        time.Time `json:"created_at"`
}

type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) CoupleIDForUser(ctx context.Context, userID int64) (int64, error) {
	row := r.db.QueryRowContext(ctx, `SELECT couple_id FROM couple_members WHERE user_id = $1`, userID)
	var id int64
	if err := row.Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}
	return id, nil
}

func (r *Repository) Create(ctx context.Context, t Task, instances []Instance) (Task, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	row := tx.QueryRowContext(ctx, `INSERT INTO tasks (couple_id, creator_user_id, title, description, period, price_cents, completion_limit) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, couple_id, creator_user_id, title, description, period, price_cents, completion_limit, created_at`, t.CoupleID, t.CreatorUserID, t.Title, t.Description, t.Period, t.PriceCents, t.CompletionLimit)
	if err := row.Scan(&t.ID, &t.CoupleID, &t.CreatorUserID, &t.Title, &t.Description, &t.Period, &t.PriceCents, &t.CompletionLimit, &t.CreatedAt); err != nil {
		return Task{}, err
	}
	for _, in := range instances {
		if _, err := tx.ExecContext(ctx, `INSERT INTO task_instances (task_id, period_key, due_date) VALUES ($1, $2, $3)`, t.ID, in.PeriodKey, in.DueDate); err != nil {
			return Task{}, err
		}
	}
	return t, tx.Commit()
}

func (r *Repository) Get(ctx context.Context, taskID int64) (Task, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, couple_id, creator_user_id, title, description, period, price_cents, completion_limit, created_at FROM tasks WHERE id = $1`, taskID)
	var t Task
	if err := row.Scan(&t.ID, &t.CoupleID, &t.CreatorUserID, &t.Title, &t.Description, &t.Period, &t.PriceCents, &t.CompletionLimit, &t.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Task{}, ErrNotFound
		}
		return Task{}, err
	}
	return t, nil
}

func (r *Repository) List(ctx context.Context, coupleID int64, period string) ([]TaskState, error) {
	q := `SELECT id, couple_id, creator_user_id, title, description, period, price_cents, completion_limit, created_at FROM tasks WHERE couple_id = $1`
	args := []any{coupleID}
	if period != "" {
		q += ` AND period = $2`
		args = append(args, period)
	}
	q += ` ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TaskState
	for rows.Next() {
		var s TaskState
		if err := rows.Scan(&s.ID, &s.CoupleID, &s.CreatorUserID, &s.Title, &s.Description, &s.Period, &s.PriceCents, &s.CompletionLimit, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		ins, debt, err := r.instances(ctx, out[i].ID, out[i].PriceCents)
		if err != nil {
			return nil, err
		}
		out[i].Instances = ins
		out[i].DebtCents = debt
	}
	return out, nil
}

func (r *Repository) instances(ctx context.Context, taskID, price int64) ([]Instance, int64, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, task_id, period_key, due_date::text, done_at, paid_at, created_at FROM task_instances WHERE task_id = $1 ORDER BY due_date`, taskID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Instance
	var debt int64
	today := time.Now().UTC().Format("2006-01-02")
	for rows.Next() {
		var in Instance
		if err := rows.Scan(&in.ID, &in.TaskID, &in.PeriodKey, &in.DueDate, &in.DoneAt, &in.PaidAt, &in.CreatedAt); err != nil {
			return nil, 0, err
		}
		if in.DoneAt == nil && in.PaidAt == nil && in.DueDate < today {
			debt += price
		}
		out = append(out, in)
	}
	return out, debt, rows.Err()
}

func (r *Repository) SetDone(ctx context.Context, taskID, instanceID int64, done bool) error {
	return r.setTime(ctx, taskID, instanceID, "done_at", done)
}
func (r *Repository) SetPaid(ctx context.Context, taskID, instanceID int64, paid bool) error {
	return r.setTime(ctx, taskID, instanceID, "paid_at", paid)
}
func (r *Repository) setTime(ctx context.Context, taskID, instanceID int64, col string, on bool) error {
	v := "NULL"
	if on {
		v = "CURRENT_TIMESTAMP"
	}
	res, err := r.db.ExecContext(ctx, `UPDATE task_instances SET `+col+` = `+v+` WHERE id = $1 AND task_id = $2`, instanceID, taskID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) AddAttachment(ctx context.Context, a Attachment) (Attachment, error) {
	row := r.db.QueryRowContext(ctx, `INSERT INTO task_attachments (task_id, uploaded_by_user_id, original_name, stored_path, content_type, size_bytes) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, task_id, uploaded_by_user_id, original_name, stored_path, content_type, size_bytes, created_at`, a.TaskID, a.UploadedByUserID, a.OriginalName, a.StoredPath, a.ContentType, a.SizeBytes)
	err := row.Scan(&a.ID, &a.TaskID, &a.UploadedByUserID, &a.OriginalName, &a.StoredPath, &a.ContentType, &a.SizeBytes, &a.CreatedAt)
	return a, err
}
