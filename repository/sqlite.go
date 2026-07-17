package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"ticket-system/models"

	// Register pure Go SQLite driver
	_ "modernc.org/sqlite"
)

type SQLiteUserRepository struct {
	db *sql.DB
}

func NewSQLiteUserRepository(db *sql.DB) *SQLiteUserRepository {
	return &SQLiteUserRepository{db: db}
}

func (r *SQLiteUserRepository) Create(ctx context.Context, user *models.User) error {
	query := `INSERT INTO users (username, password_hash) VALUES (?, ?)`
	res, err := r.db.ExecContext(ctx, query, user.Username, user.PasswordHash)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return ErrUserAlreadyExists
		}
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = id
	return nil
}

func (r *SQLiteUserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `SELECT id, username, password_hash FROM users WHERE username = ?`
	row := r.db.QueryRowContext(ctx, query, username)

	var user models.User
	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *SQLiteUserRepository) GetByID(ctx context.Context, id int64) (*models.User, error) {
	query := `SELECT id, username, password_hash FROM users WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)

	var user models.User
	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

type SQLiteTicketRepository struct {
	db *sql.DB
}

func NewSQLiteTicketRepository(db *sql.DB) *SQLiteTicketRepository {
	return &SQLiteTicketRepository{db: db}
}

func (r *SQLiteTicketRepository) Create(ctx context.Context, ticket *models.Ticket) error {
	query := `INSERT INTO tickets (title, description, status, user_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query,
		ticket.Title,
		ticket.Description,
		ticket.Status,
		ticket.UserID,
		ticket.CreatedAt.Format(time.RFC3339),
		ticket.UpdatedAt.Format(time.RFC3339),
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	ticket.ID = id
	return nil
}

func (r *SQLiteTicketRepository) ListByUserID(ctx context.Context, userID int64) ([]*models.Ticket, error) {
	query := `SELECT id, title, description, status, user_id, created_at, updated_at FROM tickets WHERE user_id = ? ORDER BY id ASC`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*models.Ticket
	for rows.Next() {
		var ticket models.Ticket
		var createdAt, updatedAt string
		err := rows.Scan(&ticket.ID, &ticket.Title, &ticket.Description, &ticket.Status, &ticket.UserID, &createdAt, &updatedAt)
		if err != nil {
			return nil, err
		}
		ticket.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		ticket.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
		result = append(result, &ticket)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	if result == nil {
		result = make([]*models.Ticket, 0)
	}
	return result, nil
}

func (r *SQLiteTicketRepository) GetByID(ctx context.Context, id int64) (*models.Ticket, error) {
	query := `SELECT id, title, description, status, user_id, created_at, updated_at FROM tickets WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)

	var ticket models.Ticket
	var createdAt, updatedAt string
	err := row.Scan(&ticket.ID, &ticket.Title, &ticket.Description, &ticket.Status, &ticket.UserID, &createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTicketNotFound
		}
		return nil, err
	}

	ticket.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	ticket.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

	return &ticket, nil
}

func (r *SQLiteTicketRepository) Update(ctx context.Context, ticket *models.Ticket) error {
	query := `UPDATE tickets SET title = ?, description = ?, status = ?, updated_at = ? WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query,
		ticket.Title,
		ticket.Description,
		ticket.Status,
		ticket.UpdatedAt.Format(time.RFC3339),
		ticket.ID,
	)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrTicketNotFound
	}
	return nil
}

// InitSQLiteSchema helper to migrate schema
func InitSQLiteSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL
	);
	
	CREATE TABLE IF NOT EXISTS tickets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT,
		status TEXT NOT NULL,
		user_id INTEGER NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);`
	_, err := db.Exec(schema)
	return err
}
