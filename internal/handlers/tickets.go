package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"ticket-system/internal/middleware"
	"ticket-system/internal/models"
	"ticket-system/internal/store"
	"ticket-system/internal/utils"
)

// TicketHandler holds dependencies for ticket-related handlers
type TicketHandler struct {
	store *store.Store
}

// NewTicketHandler constructs a TicketHandler
func NewTicketHandler(s *store.Store) *TicketHandler {
	return &TicketHandler{store: s}
}

// Create handles POST /tickets
func (h *TicketHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	var req models.CreateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	if req.Title == "" {
		utils.WriteError(w, http.StatusBadRequest, "title is required")
		return
	}

	ticket := &models.Ticket{
		Title:       req.Title,
		Description: req.Description,
		UserID:      userID,
	}

	if err := h.store.CreateTicket(ticket); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "could not create ticket")
		return
	}

	utils.WriteJSON(w, http.StatusCreated, ticket)
}

// List handles GET /tickets — returns only the caller's tickets
func (h *TicketHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	tickets := h.store.ListTicketsByUser(userID)

	// Return an empty array rather than null when there are no tickets
	if tickets == nil {
		tickets = []*models.Ticket{}
	}
	utils.WriteJSON(w, http.StatusOK, tickets)
}

// GetByID handles GET /tickets/{id}
func (h *TicketHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id := r.PathValue("id")

	ticket, err := h.store.GetTicketByID(id)
	if err != nil {
		utils.WriteError(w, http.StatusNotFound, "ticket not found")
		return
	}

	// Ownership check
	if ticket.UserID != userID {
		utils.WriteError(w, http.StatusForbidden, "access denied")
		return
	}

	utils.WriteJSON(w, http.StatusOK, ticket)
}

// UpdateStatus handles PATCH /tickets/{id}/status
func (h *TicketHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id := r.PathValue("id")

	// Verify ticket exists and caller owns it before attempting update
	ticket, err := h.store.GetTicketByID(id)
	if err != nil {
		utils.WriteError(w, http.StatusNotFound, "ticket not found")
		return
	}
	if ticket.UserID != userID {
		utils.WriteError(w, http.StatusForbidden, "access denied")
		return
	}

	var req models.UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Validate the supplied status value is a known status
	switch req.Status {
	case models.StatusOpen, models.StatusInProgress, models.StatusClosed:
		// valid
	default:
		utils.WriteError(w, http.StatusBadRequest, "status must be one of: open, in_progress, closed")
		return
	}

	updated, err := h.store.UpdateTicketStatus(id, req.Status)
	if err != nil {
		// These are business-rule errors, not server errors
		utils.WriteError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, updated)
}
