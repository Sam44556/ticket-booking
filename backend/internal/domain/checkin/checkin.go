package checkin

import (
	"errors"
	"strings"
	"time"
)

type CheckIn struct {
	ID           string
	TicketID     string
	ScannerUserID string
	CheckedInAt  time.Time
	Notes        string
}

func (c *CheckIn) Validate() error {
	if strings.TrimSpace(c.TicketID) == "" {
		return errors.New("ticket ID is required")
	}

	if strings.TrimSpace(c.ScannerUserID) == "" {
		return errors.New("scanner user ID is required")
	}

	if c.CheckedInAt.IsZero() {
		return errors.New("check-in time is required")
	}

	return nil
}
