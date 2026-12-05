package event

import "time"

type CreateEventRequest struct {
	Title         string    `json:"title" binding:"required,min=3,max=200"`
	Description   string    `json:"description" binding:"required,max=5000"`
	Venue         string    `json:"venue" binding:"required,min=2,max=255"`
	StartsAt      time.Time `json:"starts_at" binding:"required"`
	EndsAt        time.Time `json:"ends_at" binding:"required"`
	SalesStartsAt time.Time `json:"sales_starts_at" binding:"required"`
	SalesEndsAt   time.Time `json:"sales_ends_at" binding:"required"`
}

type UpdateEventRequest struct {
	Title         string    `json:"title" binding:"required,min=3,max=200"`
	Description   string    `json:"description" binding:"required,max=5000"`
	Venue         string    `json:"venue" binding:"required,min=2,max=255"`
	StartsAt      time.Time `json:"starts_at" binding:"required"`
	EndsAt        time.Time `json:"ends_at" binding:"required"`
	SalesStartsAt time.Time `json:"sales_starts_at" binding:"required"`
	SalesEndsAt   time.Time `json:"sales_ends_at" binding:"required"`
}

type EventResponse struct {
	ID            string    `json:"id"`
	OrganizerID   string    `json:"organizer_id"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	Venue         string    `json:"venue"`
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        time.Time `json:"ends_at"`
	SalesStartsAt time.Time `json:"sales_starts_at"`
	SalesEndsAt   time.Time `json:"sales_ends_at"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Used when listing events.
type ListEventsQuery struct {
	Page   int    `form:"page" binding:"omitempty,min=1"`
	Limit  int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Status string `form:"status"`
}
