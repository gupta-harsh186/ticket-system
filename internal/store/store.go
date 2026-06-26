package store

import (
	"errors"
	"sync"
	"time"

	"ticket-system/internal/models"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a resource does not exist
var ErrNotFound = errors.New("not found")

// ErrEmailTaken is returned when a duplicate email is registered
var ErrEmailTaken = errors.New("email already registered")

// ErrUsernameTaken is returned when a duplicate username is registered
var ErrUsernameTaken = errors.New("username already taken")

// Store is an in-memory, thread-safe data store
type Store struct {
	mu      sync.RWMutex
	users   map[string]*models.User   // key: user ID
	byEmail map[string]string         // email -> user ID
	tickets map[string]*models.Ticket // key: ticket ID
}

// New returns an initialised Store
func New() *Store {
	return &Store{
		users:   make(map[string]*models.User),
		byEmail: make(map[string]string),
		tickets: make(map[string]*models.Ticket),
	}
}

// ---- User operations ----

// CreateUser persists a new user and returns it (or an error on duplicate)
func (s *Store) CreateUser(u *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.byEmail[u.Email]; exists {
		return ErrEmailTaken
	}
	for _, existing := range s.users {
		if existing.Username == u.Username {
			return ErrUsernameTaken
		}
	}

	u.ID = uuid.New().String()
	u.CreatedAt = time.Now().UTC()
	s.users[u.ID] = u
	s.byEmail[u.Email] = u.ID
	return nil
}

// GetUserByEmail looks up a user by email address
func (s *Store) GetUserByEmail(email string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, ok := s.byEmail[email]
	if !ok {
		return nil, ErrNotFound
	}
	return s.users[id], nil
}

// GetUserByID looks up a user by their ID
func (s *Store) GetUserByID(id string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	return u, nil
}

// ---- Ticket operations ----

// CreateTicket persists a new ticket owned by userID
func (s *Store) CreateTicket(t *models.Ticket) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	t.ID = uuid.New().String()
	now := time.Now().UTC()
	t.CreatedAt = now
	t.UpdatedAt = now
	t.Status = models.StatusOpen
	s.tickets[t.ID] = t
	return nil
}

// GetTicketByID fetches a single ticket
func (s *Store) GetTicketByID(id string) (*models.Ticket, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.tickets[id]
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

// ListTicketsByUser returns all tickets owned by userID
func (s *Store) ListTicketsByUser(userID string) []*models.Ticket {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.Ticket, 0)
	for _, t := range s.tickets {
		if t.UserID == userID {
			result = append(result, t)
		}
	}
	return result
}

// UpdateTicketStatus atomically validates and applies a status transition
func (s *Store) UpdateTicketStatus(id string, newStatus models.TicketStatus) (*models.Ticket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.tickets[id]
	if !ok {
		return nil, ErrNotFound
	}

	// Closed tickets cannot be reopened
	if t.Status == models.StatusClosed {
		return nil, errors.New("closed ticket cannot be reopened")
	}

	// Enforce the open -> in_progress -> closed chain
	allowed, exists := models.ValidTransitions[t.Status]
	if !exists || allowed != newStatus {
		return nil, errors.New("invalid status transition")
	}

	t.Status = newStatus
	t.UpdatedAt = time.Now().UTC()
	return t, nil
}
