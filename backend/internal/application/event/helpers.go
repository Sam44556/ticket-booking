package event

import (
	"context"
	"errors"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
)

func getApprovedOrganizer(
	ctx context.Context,
	organizers organizerdomain.Repository,
	userID string,
) (*organizerdomain.Organizer, error) {

	org, err := organizers.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, organizerdomain.ErrOrganizerNotFound) {
			return nil, ErrOrganizerNotFound
		}
		return nil, err
	}

	if !org.CanManageEvents() {
		return nil, ErrOrganizerNotApproved
	}

	return org, nil
}

func getOwnedEvent(
	ctx context.Context,
	events eventdomain.Repository,
	organizerID string,
	eventID string,
) (*eventdomain.Event, error) {

	existing, err := events.GetByID(ctx, eventID)
	if err != nil {
		if errors.Is(err, eventdomain.ErrEventNotFound) {
			return nil, ErrEventNotFound
		}
		return nil, err
	}

	if existing.OrganizerID != organizerID {
		return nil, ErrUnauthorized
	}

	return existing, nil
}
