package event

import "time"

type CreateEventRequest struct {
	Title        string    `json:"title" binding:"required,min=3,max=200"`
	Description  string    `json:"description" binding:"required,max=5000"`
	Category     string    `json:"category" binding:"required"`
	VenueName    string    `json:"venue_name" binding:"required,min=2,max=255"`
	VenueAddress string    `json:"venue_address" binding:"required,min=2,max=500"`
	StartsAt     time.Time `json:"starts_at" binding:"required"`
	EndsAt       time.Time `json:"ends_at" binding:"required"`
	EventImage   string    `json:"event_image" binding:"omitempty,url"`
}

type UpdateEventRequest struct {
	Title        string    `json:"title" binding:"required,min=3,max=200"`
	Description  string    `json:"description" binding:"required,max=5000"`
	Category     string    `json:"category" binding:"required"`
	VenueName    string    `json:"venue_name" binding:"required,min=2,max=255"`
	VenueAddress string    `json:"venue_address" binding:"required,min=2,max=500"`
	StartsAt     time.Time `json:"starts_at" binding:"required"`
	EndsAt       time.Time `json:"ends_at" binding:"required"`
	EventImage   string    `json:"event_image" binding:"omitempty,url"`
}

type EventResponse struct {
	ID           string    `json:"id"`
	OrganizerID  string    `json:"organizer_id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	Category     string    `json:"category"`
	VenueName    string    `json:"venue_name"`
	VenueAddress string    `json:"venue_address"`
	StartsAt     time.Time `json:"starts_at"`
	EndsAt       time.Time `json:"ends_at"`
	EventImage   string    `json:"event_image"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Used when listing events.
type ListEventsQuery struct {
	Page   int    `form:"page" binding:"omitempty,min=1"`
	Limit  int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Status string `form:"status"`
}
