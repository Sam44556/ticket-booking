package checkin

import (
	"context"
	"errors"
	"time"

	checkindomain "github.com/Sam44556/ticket-booking/backend/internal/domain/checkin"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
)

type TicketForCheckIn struct {
	ID          string
	OrganizerID string
	Status      string
}

// Reads an individual issued ticket, not a ticket type.
type TicketReader interface {
	GetTicketForCheckIn(
		ctx context.Context,
		qrCode string,
	) (*TicketForCheckIn, error)
}

type ScanTicketUseCase struct {
	tickets     TicketReader
	staff       posdomain.Repository
	transaction CheckInTransaction
}

func NewScanTicketUseCase(
	tickets TicketReader,
	staff posdomain.Repository,
	transaction CheckInTransaction,
) *ScanTicketUseCase {
	return &ScanTicketUseCase{
		tickets:     tickets,
		staff:       staff,
		transaction: transaction,
	}
}

type ScanTicketInput struct {
	QRCode        string
	ScannerUserID string
	Notes         string
}

func (uc *ScanTicketUseCase) Execute(
	ctx context.Context,
	input ScanTicketInput,
) (*checkindomain.CheckIn, error) {
	if input.QRCode == "" || input.ScannerUserID == "" {
		return nil, ErrTicketNotValid
	}

	// 1. Find the individual ticket using its QR code.
	ticket, err := uc.tickets.GetTicketForCheckIn(ctx, input.QRCode)
	if err != nil {
		return nil, ErrTicketNotFound
	}

	// 2. Find the scanner's assignment to this organizer.
	staff, err := uc.staff.GetByUserAndOrganizer(
		ctx,
		input.ScannerUserID,
		ticket.OrganizerID,
	)
	if err != nil {
		return nil, ErrStaffNotFound
	}

	// 3. Only scanner staff can check in tickets.
	if !staff.CanScanTickets() {
		return nil, ErrUnauthorized
	}

	// 4. Check the current ticket status.
	if ticket.Status == "used" {
		return nil, errors.Join(ErrTicketNotValid, ErrTicketAlreadyUsed)
	}
	if ticket.Status != "valid" {
		return nil, ErrTicketNotValid
	}

	// 5. Perform the actual check-in in one database transaction.
	result, err := uc.transaction.CheckInTicket(
		ctx,
		ticket.ID,
		input.ScannerUserID,
		input.Notes,
		time.Now(),
	)
	if err != nil {
		if errors.Is(err, ErrTicketAlreadyUsed) {
			return nil, ErrTicketAlreadyUsed
		}

		return nil, ErrCheckInFailed
	}

	return result, nil
}
