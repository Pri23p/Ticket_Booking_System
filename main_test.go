package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"ticket-system/handlers"
	"ticket-system/middleware"
	"ticket-system/models"
	"ticket-system/repository"
)

func setupTestServer(t *testing.T, dbType string) (*httptest.Server, func()) {
	var userRepo repository.UserRepository
	var ticketRepo repository.TicketRepository
	var cleanup func() = func() {}

	if dbType == "sqlite" {
		tmpFile, err := os.CreateTemp("", "test_tickets_*.db")
		if err != nil {
			t.Fatalf("failed to create temp db file: %v", err)
		}
		dbPath := tmpFile.Name()
		tmpFile.Close()

		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatalf("failed to open sqlite: %v", err)
		}

		if err := repository.InitSQLiteSchema(db); err != nil {
			db.Close()
			os.Remove(dbPath)
			t.Fatalf("failed to init schema: %v", err)
		}

		userRepo = repository.NewSQLiteUserRepository(db)
		ticketRepo = repository.NewSQLiteTicketRepository(db)

		cleanup = func() {
			db.Close()
			os.Remove(dbPath)
		}
	} else {
		userRepo = repository.NewInMemoryUserRepository()
		ticketRepo = repository.NewInMemoryTicketRepository()
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil)) // Discard logs during tests

	rootHandler := handlers.NewRootHandler()
	healthHandler := handlers.NewHealthHandler()
	authHandler := handlers.NewAuthHandler(userRepo, logger)
	ticketHandler := handlers.NewTicketHandler(ticketRepo, logger)

	mux := http.NewServeMux()

	// Public routes
	mux.Handle("GET /", rootHandler)
	mux.Handle("GET /health", healthHandler)
	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)

	// Protected routes
	mux.Handle("POST /tickets", middleware.AuthMiddleware(http.HandlerFunc(ticketHandler.Create)))
	mux.Handle("GET /tickets", middleware.AuthMiddleware(http.HandlerFunc(ticketHandler.List)))
	mux.Handle("GET /tickets/{id}", middleware.AuthMiddleware(http.HandlerFunc(ticketHandler.GetByID)))
	mux.Handle("PATCH /tickets/{id}/status", middleware.AuthMiddleware(http.HandlerFunc(ticketHandler.UpdateStatus)))

	server := httptest.NewServer(mux)
	return server, func() {
		server.Close()
		cleanup()
	}
}

func TestHealthCheck(t *testing.T) {
	for _, dbType := range []string{"memory", "sqlite"} {
		t.Run(dbType, func(t *testing.T) {
			ts, cleanup := setupTestServer(t, dbType)
			defer cleanup()

			res, err := http.Get(ts.URL + "/health")
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()

			if res.StatusCode != http.StatusOK {
				t.Errorf("expected status OK; got %v", res.Status)
			}

			var body map[string]string
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}

			if body["status"] != "ok" {
				t.Errorf("expected status 'ok'; got '%v'", body["status"])
			}
		})
	}
}

func TestRootEndpoint(t *testing.T) {
	for _, dbType := range []string{"memory", "sqlite"} {
		t.Run(dbType, func(t *testing.T) {
			ts, cleanup := setupTestServer(t, dbType)
			defer cleanup()

			res, err := http.Get(ts.URL + "/")
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()

			if res.StatusCode != http.StatusOK {
				t.Errorf("expected status OK; got %v", res.Status)
			}

			var body map[string]string
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}

			if body["message"] != "Ticket System API is running" {
				t.Errorf("expected root message; got '%v'", body["message"])
			}

			if body["health"] != "/health" {
				t.Errorf("expected health path '/health'; got '%v'", body["health"])
			}
		})
	}
}

func TestAuthenticationFlow(t *testing.T) {
	for _, dbType := range []string{"memory", "sqlite"} {
		t.Run(dbType, func(t *testing.T) {
			ts, cleanup := setupTestServer(t, dbType)
			defer cleanup()

			// 1. Try to register
			regBody, _ := json.Marshal(models.RegisterRequest{
				Username: "alice",
				Password: "password123",
			})
			res, err := http.Post(ts.URL+"/auth/register", "application/json", bytes.NewBuffer(regBody))
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != http.StatusCreated {
				t.Errorf("expected 201 Created; got %v", res.Status)
			}

			// 2. Try to register same username again (should fail)
			res, err = http.Post(ts.URL+"/auth/register", "application/json", bytes.NewBuffer(regBody))
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != http.StatusConflict {
				t.Errorf("expected 409 Conflict; got %v", res.Status)
			}

			// 3. Login
			loginBody, _ := json.Marshal(models.LoginRequest{
				Username: "alice",
				Password: "password123",
			})
			res, err = http.Post(ts.URL+"/auth/login", "application/json", bytes.NewBuffer(loginBody))
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if res.StatusCode != http.StatusOK {
				t.Errorf("expected 200 OK; got %v", res.Status)
			}

			var loginResp models.LoginResponse
			if err := json.NewDecoder(res.Body).Decode(&loginResp); err != nil {
				t.Fatal(err)
			}

			if loginResp.Token == "" {
				t.Error("expected non-empty JWT token")
			}
		})
	}
}

func TestTicketOperations(t *testing.T) {
	for _, dbType := range []string{"memory", "sqlite"} {
		t.Run(dbType, func(t *testing.T) {
			ts, cleanup := setupTestServer(t, dbType)
			defer cleanup()

			// Register & login user 1 (Alice)
			regBody, _ := json.Marshal(models.RegisterRequest{Username: "alice", Password: "pwd"})
			http.Post(ts.URL+"/auth/register", "application/json", bytes.NewBuffer(regBody))
			loginBody, _ := json.Marshal(models.LoginRequest{Username: "alice", Password: "pwd"})
			res, _ := http.Post(ts.URL+"/auth/login", "application/json", bytes.NewBuffer(loginBody))
			var loginResp1 models.LoginResponse
			json.NewDecoder(res.Body).Decode(&loginResp1)
			res.Body.Close()

			// Register & login user 2 (Bob)
			regBody2, _ := json.Marshal(models.RegisterRequest{Username: "bob", Password: "pwd"})
			http.Post(ts.URL+"/auth/register", "application/json", bytes.NewBuffer(regBody2))
			loginBody2, _ := json.Marshal(models.LoginRequest{Username: "bob", Password: "pwd"})
			res2, _ := http.Post(ts.URL+"/auth/login", "application/json", bytes.NewBuffer(loginBody2))
			var loginResp2 models.LoginResponse
			json.NewDecoder(res2.Body).Decode(&loginResp2)
			res2.Body.Close()

			client := &http.Client{}

			// 1. Attempt to create ticket without token (should fail)
			ticketReqBody, _ := json.Marshal(models.CreateTicketRequest{
				Title:       "Server down",
				Description: "Production database is not responding",
			})
			req, _ := http.NewRequest("POST", ts.URL+"/tickets", bytes.NewBuffer(ticketReqBody))
			resp, _ := client.Do(req)
			resp.Body.Close()
			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("expected 401 Unauthorized for no token; got %v", resp.Status)
			}

			// 2. Create ticket with Alice's token
			req, _ = http.NewRequest("POST", ts.URL+"/tickets", bytes.NewBuffer(ticketReqBody))
			req.Header.Set("Authorization", "Bearer "+loginResp1.Token)
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusCreated {
				t.Errorf("expected 201 Created; got %v", resp.Status)
			}

			var createdTicket models.Ticket
			json.NewDecoder(resp.Body).Decode(&createdTicket)
			if createdTicket.ID == 0 || createdTicket.Title != "Server down" || createdTicket.Status != models.StatusOpen {
				t.Errorf("unexpected ticket details: %+v", createdTicket)
			}

			// 3. List Alice's tickets (should return 1 ticket)
			req, _ = http.NewRequest("GET", ts.URL+"/tickets", nil)
			req.Header.Set("Authorization", "Bearer "+loginResp1.Token)
			resp, _ = client.Do(req)
			var tickets []models.Ticket
			json.NewDecoder(resp.Body).Decode(&tickets)
			resp.Body.Close()
			if len(tickets) != 1 || tickets[0].ID != createdTicket.ID {
				t.Errorf("expected list of 1 ticket; got %v", len(tickets))
			}

			// 4. List Bob's tickets (should return 0 tickets)
			req, _ = http.NewRequest("GET", ts.URL+"/tickets", nil)
			req.Header.Set("Authorization", "Bearer "+loginResp2.Token)
			resp, _ = client.Do(req)
			var bobTickets []models.Ticket
			json.NewDecoder(resp.Body).Decode(&bobTickets)
			resp.Body.Close()
			if len(bobTickets) != 0 {
				t.Errorf("expected Bob to have 0 tickets; got %v", len(bobTickets))
			}

			// 5. Bob tries to access Alice's ticket directly (should fail 403)
			req, _ = http.NewRequest("GET", ts.URL+"/tickets/"+strconv.FormatInt(createdTicket.ID, 10), nil)
			req.Header.Set("Authorization", "Bearer "+loginResp2.Token)
			resp, _ = client.Do(req)
			resp.Body.Close()
			if resp.StatusCode != http.StatusForbidden {
				t.Errorf("expected 403 Forbidden; got %v", resp.Status)
			}

			// 6. Alice retrieves her ticket directly (should succeed 200)
			req, _ = http.NewRequest("GET", ts.URL+"/tickets/"+strconv.FormatInt(createdTicket.ID, 10), nil)
			req.Header.Set("Authorization", "Bearer "+loginResp1.Token)
			resp, _ = client.Do(req)
			var gotTicket models.Ticket
			json.NewDecoder(resp.Body).Decode(&gotTicket)
			resp.Body.Close()
			if gotTicket.ID != createdTicket.ID {
				t.Errorf("expected to retrieve ticket; got %+v", gotTicket)
			}

			// 7. Bob tries to update Alice's ticket status (should fail 403)
			statusReqBody, _ := json.Marshal(models.UpdateTicketStatusRequest{Status: models.StatusInProgress})
			req, _ = http.NewRequest("PATCH", ts.URL+"/tickets/"+strconv.FormatInt(createdTicket.ID, 10)+"/status", bytes.NewBuffer(statusReqBody))
			req.Header.Set("Authorization", "Bearer "+loginResp2.Token)
			resp, _ = client.Do(req)
			resp.Body.Close()
			if resp.StatusCode != http.StatusForbidden {
				t.Errorf("expected 403 Forbidden; got %v", resp.Status)
			}

			// 8. Alice updates status to in_progress (should succeed 200)
			req, _ = http.NewRequest("PATCH", ts.URL+"/tickets/"+strconv.FormatInt(createdTicket.ID, 10)+"/status", bytes.NewBuffer(statusReqBody))
			req.Header.Set("Authorization", "Bearer "+loginResp1.Token)
			resp, _ = client.Do(req)
			var updatedTicket models.Ticket
			json.NewDecoder(resp.Body).Decode(&updatedTicket)
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK || updatedTicket.Status != models.StatusInProgress {
				t.Errorf("expected 200 and status in_progress; got status %v and status %s", resp.Status, updatedTicket.Status)
			}

			// 9. Alice attempts to transition status back to open (should fail 400)
			statusOpenReqBody, _ := json.Marshal(models.UpdateTicketStatusRequest{Status: models.StatusOpen})
			req, _ = http.NewRequest("PATCH", ts.URL+"/tickets/"+strconv.FormatInt(createdTicket.ID, 10)+"/status", bytes.NewBuffer(statusOpenReqBody))
			req.Header.Set("Authorization", "Bearer "+loginResp1.Token)
			resp, _ = client.Do(req)
			resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected 400 Bad Request for back transition; got %v", resp.Status)
			}

			// 10. Alice updates status to closed (should succeed 200)
			statusClosedReqBody, _ := json.Marshal(models.UpdateTicketStatusRequest{Status: models.StatusClosed})
			req, _ = http.NewRequest("PATCH", ts.URL+"/tickets/"+strconv.FormatInt(createdTicket.ID, 10)+"/status", bytes.NewBuffer(statusClosedReqBody))
			req.Header.Set("Authorization", "Bearer "+loginResp1.Token)
			resp, _ = client.Do(req)
			json.NewDecoder(resp.Body).Decode(&updatedTicket)
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK || updatedTicket.Status != models.StatusClosed {
				t.Errorf("expected 200 and status closed; got status %v and status %s", resp.Status, updatedTicket.Status)
			}

			// 11. Alice attempts to transition closed ticket to in_progress (should fail 400)
			req, _ = http.NewRequest("PATCH", ts.URL+"/tickets/"+strconv.FormatInt(createdTicket.ID, 10)+"/status", bytes.NewBuffer(statusReqBody))
			req.Header.Set("Authorization", "Bearer "+loginResp1.Token)
			resp, _ = client.Do(req)
			resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected 400 Bad Request for editing closed ticket; got %v", resp.Status)
			}
		})
	}
}
