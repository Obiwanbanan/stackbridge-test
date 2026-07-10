package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("subscription not found")

type Subscription struct {
	ID          int64      `db:"id"`
	ServiceName string     `db:"service_name"`
	Price       int        `db:"price"`
	UserID      string     `db:"user_id"`
	StartDate   time.Time  `db:"start_date"`
	EndDate     *time.Time `db:"end_date"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
}

type ListFilter struct {
	UserID      string
	ServiceName string
	Limit       int
	Offset      int
}

type SummaryFilter struct {
	UserID      string
	ServiceName string
	From        *time.Time
	To          *time.Time
}

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

const columns = `id, service_name, price, user_id::text AS user_id, start_date, end_date, created_at, updated_at`

func (r *Repo) Create(ctx context.Context, sub Subscription) (Subscription, error) {
	rows, err := r.pool.Query(ctx,
		`INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		 VALUES ($1, $2, $3::uuid, $4, $5)
		 RETURNING `+columns,
		sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate,
	)
	if err != nil {
		return Subscription{}, fmt.Errorf("insert subscription: %w", err)
	}

	created, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Subscription])
	if err != nil {
		return Subscription{}, fmt.Errorf("insert subscription: %w", err)
	}

	return created, nil
}

func (r *Repo) GetByID(ctx context.Context, id int64) (Subscription, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+columns+` FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		return Subscription{}, fmt.Errorf("select subscription: %w", err)
	}

	sub, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Subscription])
	if errors.Is(err, pgx.ErrNoRows) {
		return Subscription{}, ErrNotFound
	}
	if err != nil {
		return Subscription{}, fmt.Errorf("select subscription: %w", err)
	}

	return sub, nil
}

func (r *Repo) Update(ctx context.Context, sub Subscription) (Subscription, error) {
	rows, err := r.pool.Query(ctx,
		`UPDATE subscriptions
		 SET service_name = $1, price = $2, user_id = $3::uuid, start_date = $4, end_date = $5, updated_at = now()
		 WHERE id = $6
		 RETURNING `+columns,
		sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, sub.ID,
	)
	if err != nil {
		return Subscription{}, fmt.Errorf("update subscription: %w", err)
	}

	updated, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Subscription])
	if errors.Is(err, pgx.ErrNoRows) {
		return Subscription{}, ErrNotFound
	}
	if err != nil {
		return Subscription{}, fmt.Errorf("update subscription: %w", err)
	}

	return updated, nil
}

func (r *Repo) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *Repo) List(ctx context.Context, f ListFilter) ([]Subscription, error) {
	conds, args, i := filterConditions(f.UserID, f.ServiceName, nil, nil)

	query := `SELECT ` + columns + ` FROM subscriptions`
	if len(conds) > 0 {
		query += ` WHERE ` + strings.Join(conds, ` AND `)
	}
	query += fmt.Sprintf(` ORDER BY id LIMIT $%d OFFSET $%d`, i, i+1)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}

	subs, err := pgx.CollectRows(rows, pgx.RowToStructByName[Subscription])
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}

	return subs, nil
}

func (r *Repo) Summary(ctx context.Context, f SummaryFilter) (int64, error) {
	conds, args, _ := filterConditions(f.UserID, f.ServiceName, f.To, f.From)

	query := `SELECT COALESCE(SUM(price), 0) FROM subscriptions`
	if len(conds) > 0 {
		query += ` WHERE ` + strings.Join(conds, ` AND `)
	}

	var total int64
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("summary subscriptions: %w", err)
	}

	return total, nil
}

func filterConditions(userID string, serviceName string, to *time.Time, from *time.Time) ([]string, []any, int) {
	var conds []string
	var args []any
	i := 1

	if userID != "" {
		conds = append(conds, fmt.Sprintf("user_id = $%d::uuid", i))
		args = append(args, userID)
		i++
	}
	if serviceName != "" {
		conds = append(conds, fmt.Sprintf("service_name = $%d", i))
		args = append(args, serviceName)
		i++
	}
	if to != nil {
		conds = append(conds, fmt.Sprintf("start_date <= $%d", i))
		args = append(args, *to)
		i++
	}
	if from != nil {
		conds = append(conds, fmt.Sprintf("COALESCE(end_date, 'infinity'::date) >= $%d", i))
		args = append(args, *from)
		i++
	}

	return conds, args, i
}
