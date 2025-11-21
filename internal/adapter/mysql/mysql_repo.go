package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app/domain"
)

type MySQLRepo struct {
	db *sql.DB
}

type Config struct {
	DSN             string // user:pass@tcp(host:3306)/dbname?parseTime=true
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	QueryTimeout    time.Duration
}

func New(cfg Config) (*MySQLRepo, error) {
	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("mysql open: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	// ping with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("mysql ping: %w", err)
	}

	return &MySQLRepo{db: db}, nil
}

func (r *MySQLRepo) Save(ctx context.Context, o *domain.Order) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	// Idempotency: do not insert duplicates
	var exists string
	err := r.db.QueryRowContext(ctx, `
        SELECT vertex_order_id FROM orders WHERE vertex_order_id = ?
    `, o.VertexOrderID).Scan(&exists)

	if err == nil {
		// already exists — safe return
		return nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("mysql save check: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
        INSERT INTO orders (
            vertex_order_id, client_id, symbol, side, volume, type, status,
            created_at, updated_at
        )
        VALUES (?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
    `,
		o.VertexOrderID,
		o.ClientID,
		o.Symbol,
		o.Side,
		o.Volume,
		o.Type,
		o.Status,
	)

	if err != nil {
		return fmt.Errorf("mysql save exec: %w", err)
	}

	return nil
}

func (r *MySQLRepo) Update(ctx context.Context, o *domain.Order) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	res, err := r.db.ExecContext(ctx, `
        UPDATE orders
        SET status = ?, updated_at = NOW()
        WHERE vertex_order_id = ?
    `,
		o.Status,
		o.VertexOrderID,
	)

	if err != nil {
		return fmt.Errorf("mysql update exec: %w", err)
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.New("order not found")
	}

	return nil
}

func (r *MySQLRepo) Get(ctx context.Context, vertexOrderID string) (*domain.Order, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row := r.db.QueryRowContext(ctx, `
        SELECT client_id, symbol, side, volume, type, status
        FROM orders
        WHERE vertex_order_id = ?
    `, vertexOrderID)

	var o domain.Order
	o.VertexOrderID = vertexOrderID

	err := row.Scan(
		&o.ClientID,
		&o.Symbol,
		&o.Side,
		&o.Volume,
		&o.Type,
		&o.Status,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("mysql get: %w", err)
	}
	return &o, nil
}

func (r *MySQLRepo) Close() error {
	if r.db != nil {
		return r.db.Close()
	}
	return nil
}
