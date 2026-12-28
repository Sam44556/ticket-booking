package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authapp "github.com/Sam44556/ticket-booking/backend/internal/application/auth"
	eventapp "github.com/Sam44556/ticket-booking/backend/internal/application/event"
	eventhandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/event"
	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	"github.com/gin-gonic/gin"
)

type stubVerifier struct {
	userID string
	role   string
}

func (s stubVerifier) Verify(string) (*authapp.TokenClaims, error) {
	if s.userID == "" {
		return &authapp.TokenClaims{UserID: "u1", Role: "organizer"}, nil
	}
	return &authapp.TokenClaims{UserID: s.userID, Role: s.role}, nil
}

type stubOrganizerRepo struct {
	byUser map[string]*organizerdomain.Organizer
}

func (r *stubOrganizerRepo) Create(_ context.Context, _ *organizerdomain.Organizer) error {
	return nil
}

func (r *stubOrganizerRepo) GetByID(_ context.Context, _ string) (*organizerdomain.Organizer, error) {
	return nil, organizerdomain.ErrOrganizerNotFound
}

func (r *stubOrganizerRepo) GetByUserID(_ context.Context, userID string) (*organizerdomain.Organizer, error) {
	org, ok := r.byUser[userID]
	if !ok {
		return nil, organizerdomain.ErrOrganizerNotFound
	}
	return org, nil
}

func (r *stubOrganizerRepo) Update(_ context.Context, _ *organizerdomain.Organizer) error {
	return nil
}

type stubEventRepo struct {
	items []*eventdomain.Event
}

func (r *stubEventRepo) Create(_ context.Context, evt *eventdomain.Event) error {
	r.items = append(r.items, evt)
	return nil
}

func (r *stubEventRepo) GetByID(_ context.Context, id string) (*eventdomain.Event, error) {
	for _, evt := range r.items {
		if evt.ID == id {
			return evt, nil
		}
	}
	return nil, eventdomain.ErrEventNotFound
}

func (r *stubEventRepo) GetByOrganizerID(_ context.Context, organizerID string) ([]*eventdomain.Event, error) {
	out := make([]*eventdomain.Event, 0)
	for _, evt := range r.items {
		if evt.OrganizerID == organizerID {
			out = append(out, evt)
		}
	}
	return out, nil
}

func (r *stubEventRepo) GetPublished(_ context.Context) ([]*eventdomain.Event, error) {
	out := make([]*eventdomain.Event, 0)
	for _, evt := range r.items {
		if evt.Status == eventdomain.StatusPublished {
			out = append(out, evt)
		}
	}
	return out, nil
}

func (r *stubEventRepo) GetPublishedByID(_ context.Context, id string) (*eventdomain.Event, error) {
	for _, evt := range r.items {
		if evt.ID == id && evt.Status == eventdomain.StatusPublished {
			return evt, nil
		}
	}
	return nil, eventdomain.ErrEventNotFound
}

func (r *stubEventRepo) Update(_ context.Context, _ *eventdomain.Event) error {
	return nil
}

func (r *stubEventRepo) Delete(_ context.Context, _ string) error {
	return nil
}

func TestRegisterRoutesDoesNotPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()

	Register(engine, Handlers{}, Dependencies{JWTVerifier: stubVerifier{}})

	if len(engine.Routes()) == 0 {
		t.Fatal("expected routes to be registered")
	}

	expectedRoutes := map[string]bool{
		"GET /api/organizer/events": false,
		"GET /api/pos/events":       false,
		"GET /api/pos/my-sales":     false,
		"POST /api/pos/sales":       false,
		"GET /api/scanner/events":   false,
		"POST /api/check-ins/scan":  false,
		"GET /api/check-ins":        false,
	}
	for _, r := range engine.Routes() {
		key := r.Method + " " + r.Path
		if _, ok := expectedRoutes[key]; ok {
			expectedRoutes[key] = true
		}
	}
	for key, found := range expectedRoutes {
		if !found {
			t.Fatalf("expected route %s to be registered", key)
		}
	}
}

func TestOrganizerEventsEndpointCreateAndList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()

	orgRepo := &stubOrganizerRepo{
		byUser: map[string]*organizerdomain.Organizer{
			"user-1": {
				ID:                 "org-1",
				UserID:             "user-1",
				OrganizationName:   "Acme Events",
				ContactEmail:       "acme@example.com",
				VerificationStatus: organizerdomain.StatusApproved,
			},
		},
	}
	eventRepo := &stubEventRepo{}

	handler := eventhandler.NewHandler(
		eventapp.NewCreateUseCase(eventRepo, orgRepo),
		eventapp.NewGetUseCase(eventRepo, orgRepo),
		eventapp.NewListUseCase(eventRepo, orgRepo),
		eventapp.NewUpdateUseCase(eventRepo, orgRepo),
		eventapp.NewPublishUseCase(eventRepo, orgRepo),
		eventapp.NewCancelUseCase(eventRepo, orgRepo),
		eventapp.NewDeleteUseCase(eventRepo, orgRepo),
	)

	Register(
		engine,
		Handlers{Event: handler},
		Dependencies{JWTVerifier: stubVerifier{userID: "user-1", role: "organizer"}},
	)

	// 1. Empty state returns 200 with "data": [] (never 404 or omitted data).
	emptyReq := httptest.NewRequest(http.MethodGet, "/api/organizer/events", nil)
	emptyReq.Header.Set("Authorization", "Bearer test-token")
	emptyRec := httptest.NewRecorder()
	engine.ServeHTTP(emptyRec, emptyReq)

	if emptyRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for GET /api/organizer/events, got %d (%s)", emptyRec.Code, emptyRec.Body.String())
	}

	var emptyEnvelope struct {
		Success bool              `json:"success"`
		Data    []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(emptyRec.Body.Bytes(), &emptyEnvelope); err != nil {
		t.Fatalf("failed to decode empty response: %v", err)
	}
	if !emptyEnvelope.Success || emptyEnvelope.Data == nil || len(emptyEnvelope.Data) != 0 {
		t.Fatalf("expected success=true and empty slice data:[], got %s", emptyRec.Body.String())
	}

	// 2. Creating an event associates it with org-1 and GET /api/organizer/events returns it even as draft.
	startsAt := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
	endsAt := time.Now().Add(28 * time.Hour).UTC().Format(time.RFC3339)
	body := `{"title":"Founder Summit","description":"Annual organizer event showcase","category":"conference","venue_name":"Main Hall","venue_address":"Addis Ababa","starts_at":"` + startsAt + `","ends_at":"` + endsAt + `"}`

	createReq := httptest.NewRequest(http.MethodPost, "/api/events", bytes.NewBufferString(body))
	createReq.Header.Set("Authorization", "Bearer test-token")
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	engine.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for POST /api/events, got %d (%s)", createRec.Code, createRec.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/organizer/events", nil)
	listReq.Header.Set("Authorization", "Bearer test-token")
	listRec := httptest.NewRecorder()
	engine.ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 after event creation, got %d (%s)", listRec.Code, listRec.Body.String())
	}

	var listEnvelope struct {
		Success bool `json:"success"`
		Data    []struct {
			ID          string `json:"id"`
			OrganizerID string `json:"organizer_id"`
			Title       string `json:"title"`
			Status      string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listEnvelope); err != nil {
		t.Fatalf("failed to decode list response: %v", err)
	}
	if len(listEnvelope.Data) != 1 || listEnvelope.Data[0].Title != "Founder Summit" || listEnvelope.Data[0].OrganizerID != "org-1" || listEnvelope.Data[0].Status != "draft" {
		t.Fatalf("unexpected organizer events response: %s", listRec.Body.String())
	}
}
