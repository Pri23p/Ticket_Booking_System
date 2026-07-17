package repository

import (
	"context"
	"errors"
	"ticket-system/models"
)

var (
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrUserNotFound      = errors.New("user not found")
	ErrTicketNotFound    = errors.New("ticket not found")
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	GetByID(ctx context.Context, id int64) (*models.User, error)
}

type TicketRepository interface {
	Create(ctx context.Context, ticket *models.Ticket) error
	ListByUserID(ctx context.Context, userID int64) ([]*models.Ticket, error)
	GetByID(ctx context.Context, id int64) (*models.Ticket, error)
	Update(ctx context.Context, ticket *models.Ticket) error
}
