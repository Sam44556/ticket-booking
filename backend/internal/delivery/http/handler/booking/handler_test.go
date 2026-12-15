package booking

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	bookingapp "github.com/Sam44556/ticket-booking/backend/internal/application/booking"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
	"github.com/gin-gonic/gin"
)

func testHandler(events map[string]*eventdomain.Event, tickets map[string]*ticketdomain.TicketType) *Handler {
	bookings := bookingapp.NewCreateUseCase(
		newHandlerBookingRepo(),
		&handlerEventRepo{byID: events},
		&handlerTicketRepo{byID: tickets},
		&handlerBookingTx{},
	)
	return NewHandler(bookings, nil, nil, nil)
}

func TestCreateBookingHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	events := map[string]*eventdomain.Event{
		"event-1": {
			ID: "event-1", Status: eventdomain.StatusPublished,
			StartsAt: time.Now(), EndsAt: time.Now().Add(time.Hour),
		},
	}
	tickets := map[string]*ticketdomain.TicketType{
		"tt-1": {
			ID: "tt-1", EventID: "event-1", Name: "Regular", Type: ticketdomain.TypeRegular,
			Price: 1500, QuantityTotal: 10, MaxPerOrder: 4, IsActive: true,
		},
	}

	call := func(body string, userID string) *httptest.ResponseRecorder {
		h := testHandler(events, tickets)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewBufferString(body))
		c.Request.Header.Set("Content-Type", "application/json")
		if userID != "" {
			c.Set(middleware.UserIDKey, userID)
		}
		h.Create(c)
		return rec
	}

	t.Run("requires authentication", func(t *testing.T) {
		rec := call(`{}`, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status %d", rec.Code)
		}
	})

	t.Run("rejects invalid JSON", func(t *testing.T) {
		rec := call(`{`, "user-1")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("rejects a missing required field", func(t *testing.T) {
		rec := call(`{"event_id":"event-1"}`, "user-1")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status %d", rec.Code)
		}
	})

	t.Run("returns 201 when the use case succeeds", func(t *testing.T) {
		body := `{
			"event_id":"event-1",
			"buyer_name":"Ada Lovelace",
			"buyer_email":"ada@example.com",
			"buyer_phone":"0911000000",
			"idempotency_key":"idem-12345678",
			"items":[{"ticket_type_id":"tt-1","quantity":2}]
		}`
		rec := call(body, "user-1")
		if rec.Code != http.StatusCreated {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
		var payload map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if payload["success"] != true {
			t.Fatalf("%v", payload)
		}
		data, _ := payload["data"].(map[string]any)
		if data["total_amount"] != float64(3000) || data["status"] != "pending" {
			t.Fatalf("%v", data)
		}
	})

	t.Run("returns 400 when inventory is insufficient", func(t *testing.T) {
		short := map[string]*ticketdomain.TicketType{
			"tt-1": {
				ID: "tt-1", EventID: "event-1", Name: "Regular", Type: ticketdomain.TypeRegular,
				Price: 1500, QuantityTotal: 1, MaxPerOrder: 4, IsActive: true,
			},
		}
		h := testHandler(events, short)
		body := `{
			"event_id":"event-1",
			"buyer_name":"Ada Lovelace",
			"buyer_email":"ada@example.com",
			"buyer_phone":"0911000000",
			"idempotency_key":"idem-12345678",
			"items":[{"ticket_type_id":"tt-1","quantity":2}]
		}`
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewBufferString(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set(middleware.UserIDKey, "user-1")
		h.Create(c)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
	})
}
