package checkin

import (
	"strings"
	"testing"
	"time"
)

func TestCheckInValidate(t *testing.T) {
	valid := &CheckIn{
		TicketID:      "ticket-1",
		ScannerUserID: "scanner-1",
		CheckedInAt:   time.Now(),
	}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}

	valid.TicketID = " "
	if err := valid.Validate(); err == nil || !strings.Contains(err.Error(), "ticket ID") {
		t.Fatalf("expected ticket id error, got %v", err)
	}

	valid.TicketID = "ticket-1"
	valid.ScannerUserID = ""
	if err := valid.Validate(); err == nil || !strings.Contains(err.Error(), "scanner") {
		t.Fatalf("expected scanner error, got %v", err)
	}

	valid.ScannerUserID = "scanner-1"
	valid.CheckedInAt = time.Time{}
	if err := valid.Validate(); err == nil || !strings.Contains(err.Error(), "check-in time") {
		t.Fatalf("expected time error, got %v", err)
	}
}
