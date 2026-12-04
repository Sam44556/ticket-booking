package pos

import (
	"strings"
	"time"
)

type StaffRole string

const (
	RolePOSOperator StaffRole = "pos_operator"
	RoleScanner     StaffRole = "scanner"
)

type Staff struct {
	ID          string
	OrganizerID string
	UserID      string
	StaffRole   StaffRole
	AssignedBy  string
	CreatedAt   time.Time
}

func (s *Staff) Validate() error {
	if strings.TrimSpace(s.OrganizerID) == "" {
		return ErrOrganizerIDRequired
	}

	if strings.TrimSpace(s.UserID) == "" {
		return ErrUserIDRequired
	}

	if strings.TrimSpace(s.AssignedBy) == "" {
		return ErrAssignedByRequired
	}

	if s.StaffRole != RolePOSOperator && s.StaffRole != RoleScanner {
		return ErrInvalidStaffRole
	}

	return nil
}

func (s *Staff) CanSellTickets() bool {
	return s.StaffRole == RolePOSOperator
}

func (s *Staff) CanScanTickets() bool {
	return s.StaffRole == RoleScanner
}

func (s *Staff) IsPOSOperator() bool {
	return s.StaffRole == RolePOSOperator
}

func (s *Staff) IsScanner() bool {
	return s.StaffRole == RoleScanner
}
