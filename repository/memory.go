package repository

import (
	"context"
	"sync"
	"ticket-system/models"
)

type InMemoryUserRepository struct {
	mu     sync.RWMutex
	users  map[int64]*models.User
	byName map[string]*models.User
	nextID int64
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users:  make(map[int64]*models.User),
		byName: make(map[string]*models.User),
		nextID: 1,
	}
}

func (r *InMemoryUserRepository) Create(ctx context.Context, user *models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.byName[user.Username]; exists {
		return ErrUserAlreadyExists
	}

	user.ID = r.nextID
	r.nextID++

	r.users[user.ID] = user
	r.byName[user.Username] = user
	return nil
}

func (r *InMemoryUserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.byName[username]
	if !exists {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (r *InMemoryUserRepository) GetByID(ctx context.Context, id int64) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, ErrUserNotFound
	}
	return user, nil
}

type InMemoryTicketRepository struct {
	mu      sync.RWMutex
	tickets map[int64]*models.Ticket
	nextID  int64
}

func NewInMemoryTicketRepository() *InMemoryTicketRepository {
	return &InMemoryTicketRepository{
		tickets: make(map[int64]*models.Ticket),
		nextID:  1,
	}
}

func (r *InMemoryTicketRepository) Create(ctx context.Context, ticket *models.Ticket) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	ticket.ID = r.nextID
	r.nextID++

	r.tickets[ticket.ID] = ticket
	return nil
}

func (r *InMemoryTicketRepository) ListByUserID(ctx context.Context, userID int64) ([]*models.Ticket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*models.Ticket
	for _, ticket := range r.tickets {
		if ticket.UserID == userID {
			// Create a copy to prevent race conditions when reading/writing outside of mutex
			ticketCopy := *ticket
			result = append(result, &ticketCopy)
		}
	}
	if result == nil {
		result = make([]*models.Ticket, 0)
	}
	return result, nil
}

func (r *InMemoryTicketRepository) GetByID(ctx context.Context, id int64) (*models.Ticket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ticket, exists := r.tickets[id]
	if !exists {
		return nil, ErrTicketNotFound
	}
	ticketCopy := *ticket
	return &ticketCopy, nil
}

func (r *InMemoryTicketRepository) Update(ctx context.Context, ticket *models.Ticket) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tickets[ticket.ID]; !exists {
		return ErrTicketNotFound
	}

	ticketCopy := *ticket
	r.tickets[ticket.ID] = &ticketCopy
	return nil
}
