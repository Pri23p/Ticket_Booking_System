package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"ticket-system/middleware"
	"ticket-system/models"
	"ticket-system/repository"
)

type TicketHandler struct {
	ticketRepo repository.TicketRepository
	logger     *slog.Logger
}

func NewTicketHandler(ticketRepo repository.TicketRepository, logger *slog.Logger) *TicketHandler {
	return &TicketHandler{
		ticketRepo: ticketRepo,
		logger:     logger,
	}
}

func (h *TicketHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID, username, err := middleware.GetUserFromContext(r.Context())
	if err != nil {
		h.logger.Warn("Unauthorized access attempt to Create Ticket")
		WriteJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.CreateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Failed to decode ticket creation request", slog.Any("error", err), slog.Int64("user_id", userID))
		WriteJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Title == "" {
		h.logger.Warn("Ticket creation request missing title", slog.Int64("user_id", userID))
		WriteJSONError(w, http.StatusBadRequest, "ticket title is required")
		return
	}

	now := time.Now()
	ticket := &models.Ticket{
		Title:       req.Title,
		Description: req.Description,
		Status:      models.StatusOpen,
		UserID:      userID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := h.ticketRepo.Create(r.Context(), ticket); err != nil {
		h.logger.Error("Failed to persist ticket in database", slog.Any("error", err), slog.Int64("user_id", userID))
		WriteJSONError(w, http.StatusInternalServerError, "failed to create ticket")
		return
	}

	h.logger.Info("Ticket created successfully",
		slog.Int64("ticket_id", ticket.ID),
		slog.Int64("user_id", userID),
		slog.String("username", username),
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(ticket)
}

func (h *TicketHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID, username, err := middleware.GetUserFromContext(r.Context())
	if err != nil {
		h.logger.Warn("Unauthorized access attempt to List Tickets")
		WriteJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	tickets, err := h.ticketRepo.ListByUserID(r.Context(), userID)
	if err != nil {
		h.logger.Error("Failed to fetch tickets list from database", slog.Any("error", err), slog.Int64("user_id", userID))
		WriteJSONError(w, http.StatusInternalServerError, "failed to list tickets")
		return
	}

	h.logger.Info("Tickets listed successfully",
		slog.Int("count", len(tickets)),
		slog.Int64("user_id", userID),
		slog.String("username", username),
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(tickets)
}

func (h *TicketHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID, username, err := middleware.GetUserFromContext(r.Context())
	if err != nil {
		h.logger.Warn("Unauthorized access attempt to Get Ticket By ID")
		WriteJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Warn("Get ticket: invalid ID format", slog.String("raw_id", idStr), slog.Int64("user_id", userID))
		WriteJSONError(w, http.StatusBadRequest, "invalid ticket ID")
		return
	}

	ticket, err := h.ticketRepo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrTicketNotFound) {
			h.logger.Warn("Get ticket: ticket not found", slog.Int64("ticket_id", id), slog.Int64("user_id", userID))
			WriteJSONError(w, http.StatusNotFound, "ticket not found")
			return
		}
		h.logger.Error("Database error during ticket fetch", slog.Any("error", err), slog.Int64("ticket_id", id))
		WriteJSONError(w, http.StatusInternalServerError, "failed to retrieve ticket")
		return
	}

	if ticket.UserID != userID {
		h.logger.Warn("Forbidden ticket access attempt",
			slog.Int64("ticket_id", id),
			slog.Int64("ticket_owner_id", ticket.UserID),
			slog.Int64("requesting_user_id", userID),
			slog.String("username", username),
		)
		WriteJSONError(w, http.StatusForbidden, "you do not have permission to view this ticket")
		return
	}

	h.logger.Info("Ticket retrieved successfully", slog.Int64("ticket_id", id), slog.Int64("user_id", userID))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(ticket)
}

func (h *TicketHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID, username, err := middleware.GetUserFromContext(r.Context())
	if err != nil {
		h.logger.Warn("Unauthorized access attempt to Update Ticket Status")
		WriteJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Warn("Update status: invalid ID format", slog.String("raw_id", idStr), slog.Int64("user_id", userID))
		WriteJSONError(w, http.StatusBadRequest, "invalid ticket ID")
		return
	}

	var req models.UpdateTicketStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Failed to decode ticket status update request", slog.Any("error", err), slog.Int64("ticket_id", id))
		WriteJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Status != models.StatusOpen && req.Status != models.StatusInProgress && req.Status != models.StatusClosed {
		h.logger.Warn("Invalid status update value", slog.String("status", string(req.Status)), slog.Int64("ticket_id", id))
		WriteJSONError(w, http.StatusBadRequest, "invalid status value")
		return
	}

	ticket, err := h.ticketRepo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrTicketNotFound) {
			h.logger.Warn("Update status: ticket not found", slog.Int64("ticket_id", id))
			WriteJSONError(w, http.StatusNotFound, "ticket not found")
			return
		}
		h.logger.Error("Database error fetching ticket for status update", slog.Any("error", err), slog.Int64("ticket_id", id))
		WriteJSONError(w, http.StatusInternalServerError, "failed to retrieve ticket")
		return
	}

	if ticket.UserID != userID {
		h.logger.Warn("Forbidden ticket status update attempt",
			slog.Int64("ticket_id", id),
			slog.Int64("ticket_owner_id", ticket.UserID),
			slog.Int64("requesting_user_id", userID),
			slog.String("username", username),
		)
		WriteJSONError(w, http.StatusForbidden, "you do not have permission to update this ticket")
		return
	}

	if ticket.Status != req.Status {
		if ticket.Status == models.StatusClosed {
			h.logger.Warn("Blocked invalid status flow: closed ticket cannot be updated",
				slog.Int64("ticket_id", id),
				slog.String("attempted_status", string(req.Status)),
			)
			WriteJSONError(w, http.StatusBadRequest, "cannot update status of a closed ticket")
			return
		}

		if ticket.Status == models.StatusInProgress && req.Status == models.StatusOpen {
			h.logger.Warn("Blocked invalid status flow: cannot move in_progress back to open",
				slog.Int64("ticket_id", id),
				slog.String("attempted_status", string(req.Status)),
			)
			WriteJSONError(w, http.StatusBadRequest, "cannot move ticket from in_progress back to open")
			return
		}
	}

	oldStatus := ticket.Status
	ticket.Status = req.Status
	ticket.UpdatedAt = time.Now()

	if err := h.ticketRepo.Update(r.Context(), ticket); err != nil {
		h.logger.Error("Failed to update ticket status in database", slog.Any("error", err), slog.Int64("ticket_id", id))
		WriteJSONError(w, http.StatusInternalServerError, "failed to update ticket status")
		return
	}

	h.logger.Info("Ticket status updated successfully",
		slog.Int64("ticket_id", id),
		slog.String("old_status", string(oldStatus)),
		slog.String("new_status", string(ticket.Status)),
		slog.Int64("user_id", userID),
		slog.String("username", username),
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(ticket)
}
