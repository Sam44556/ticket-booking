package pos

import (
	"context"
	"strings"
	"time"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AssignStaffUseCase struct {
	users      userdomain.Repository
	organizers organizerdomain.Repository
	staff      posdomain.Repository
}

func NewAssignStaffUseCase(
	users userdomain.Repository,
	organizers organizerdomain.Repository,
	staff posdomain.Repository,
) *AssignStaffUseCase {
	return &AssignStaffUseCase{
		users:      users,
		organizers: organizers,
		staff:      staff,
	}
}

type AssignStaffInput struct {
	OrganizerUserID string
	StaffUserID     string
	FullName        string
	Email           string
	Phone           string
	Password        string
	Role            posdomain.StaffRole
}

type StaffMemberDetails struct {
	Staff    *posdomain.Staff
	FullName string
	Email    string
	Phone    string
}

func (uc *AssignStaffUseCase) Execute(
	ctx context.Context,
	input AssignStaffInput,
) (*StaffMemberDetails, error) {
	// 1. Find the logged-in user's organizer account.
	organizer, err := uc.organizers.GetByUserID(ctx, input.OrganizerUserID)
	if err != nil {
		return nil, ErrOrganizerNotFound
	}

	// 2. Only approved organizers can assign staff.
	if !organizer.CanManageEvents() {
		return nil, ErrUnauthorized
	}

	// 3. Only these two roles are allowed.
	if input.Role != posdomain.RolePOSOperator &&
		input.Role != posdomain.RoleScanner {
		return nil, ErrInvalidStaffRole
	}

	var staffUser *userdomain.User
	if strings.TrimSpace(input.StaffUserID) != "" {
		staffUser, err = uc.users.GetByID(ctx, input.StaffUserID)
		if err != nil {
			return nil, ErrUserNotFound
		}
	} else {
		fullName := strings.TrimSpace(input.FullName)
		email := strings.TrimSpace(strings.ToLower(input.Email))
		phone := strings.TrimSpace(input.Phone)
		if fullName == "" || email == "" || len(input.Password) < 8 {
			return nil, ErrInvalidStaffInput
		}

		exists, existsErr := uc.users.ExistsByEmail(ctx, email)
		if existsErr != nil {
			return nil, existsErr
		}
		if exists {
			return nil, ErrEmailAlreadyExists
		}

		hashedPassword, hashErr := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if hashErr != nil {
			return nil, hashErr
		}

		now := time.Now()
		staffUser = &userdomain.User{
			ID:           uuid.New().String(),
			FullName:     fullName,
			Email:        email,
			Phone:        phone,
			PasswordHash: string(hashedPassword),
			Role:         userdomain.Role(input.Role),
			IsActive:     true,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := staffUser.Validate(); err != nil {
			return nil, ErrInvalidStaffInput
		}
		if err := uc.users.Create(ctx, staffUser); err != nil {
			return nil, err
		}
	}

	// 4. Prevent assigning the same user twice to this organizer.
	if _, err = uc.staff.GetByUserAndOrganizer(ctx, staffUser.ID, organizer.ID); err == nil {
		return nil, ErrStaffAlreadyExists
	}

	// 5. Create the staff assignment.
	now := time.Now()
	staff := &posdomain.Staff{
		ID:          uuid.New().String(),
		OrganizerID: organizer.ID,
		UserID:      staffUser.ID,
		AssignedBy:  input.OrganizerUserID,
		StaffRole:   input.Role,
		CreatedAt:   now,
	}

	if err := staff.Validate(); err != nil {
		return nil, err
	}

	if err := uc.staff.Create(ctx, staff); err != nil {
		return nil, err
	}

	return &StaffMemberDetails{
		Staff:    staff,
		FullName: staffUser.FullName,
		Email:    staffUser.Email,
		Phone:    staffUser.Phone,
	}, nil
}
