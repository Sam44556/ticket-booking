package organizer

import (
	"encoding/base64"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/Sam44556/ticket-booking/backend/internal/application/organizer"
	organizerdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/organizer"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	"github.com/gin-gonic/gin"
)

const maxVerificationImageBytes = 2 << 20 // 2 MB

type Handler struct {
	register       *organizer.RegisterUseCase
	listPending    *organizer.ListPendingUseCase
	getMyOrganizer *organizer.GetMyOrganizerUseCase
	getOrganizer   *organizer.GetOrganizerUseCase
	update         *organizer.UpdateUseCase
	approve        *organizer.ApproveUseCase
	reject         *organizer.RejectUseCase
}

func NewHandler(
	register *organizer.RegisterUseCase,
	listPending *organizer.ListPendingUseCase,
	getMyOrganizer *organizer.GetMyOrganizerUseCase,
	getOrganizer *organizer.GetOrganizerUseCase,
	update *organizer.UpdateUseCase,
	approve *organizer.ApproveUseCase,
	reject *organizer.RejectUseCase,
) *Handler {
	return &Handler{
		register:       register,
		listPending:    listPending,
		getMyOrganizer: getMyOrganizer,
		getOrganizer:   getOrganizer,
		update:         update,
		approve:        approve,
		reject:         reject,
	}
}

func toOrganizerResponse(org *organizerdomain.Organizer) organizerdto.OrganizerResponse {
	return organizerdto.OrganizerResponse{
		ID:                   org.ID,
		UserID:               org.UserID,
		OrganizationName:     org.OrganizationName,
		ContactEmail:         org.ContactEmail,
		ContactPhone:         org.ContactPhone,
		Description:          org.Description,
		Address:              org.Address,
		VerificationDocument: org.VerificationDocument,
		VerificationStatus:   string(org.VerificationStatus),
		CreatedAt:            org.CreatedAt,
		UpdatedAt:            org.UpdatedAt,
	}
}

func isAllowedImageDataURL(doc string) bool {
	if len(doc) == 0 || len(doc) > 3*1024*1024 {
		return false
	}
	for _, prefix := range []string{
		"data:image/jpeg;base64,",
		"data:image/jpg;base64,",
		"data:image/png;base64,",
		"data:image/webp;base64,",
	} {
		if strings.HasPrefix(doc, prefix) {
			encoded := strings.TrimPrefix(doc, prefix)
			_, err := base64.StdEncoding.DecodeString(encoded)
			return err == nil
		}
	}
	return false
}

func bindRegisterRequest(c *gin.Context) (organizerdto.RegisterOrganizerRequest, bool) {
	var req organizerdto.RegisterOrganizerRequest
	contentType := c.ContentType()
	if strings.HasPrefix(contentType, "multipart/form-data") {
		req.OrganizationName = strings.TrimSpace(c.PostForm("organization_name"))
		req.ContactEmail = strings.TrimSpace(c.PostForm("contact_email"))
		req.ContactPhone = strings.TrimSpace(c.PostForm("contact_phone"))
		req.Description = strings.TrimSpace(c.PostForm("description"))
		req.Address = strings.TrimSpace(c.PostForm("address"))

		fileHeader, err := c.FormFile("verification_document")
		if err != nil {
			fileHeader, err = c.FormFile("photo")
		}
		if err == nil && fileHeader != nil {
			if fileHeader.Size > maxVerificationImageBytes {
				response.ValidationFail(c, "Verification photo must be 2 MB or smaller")
				return req, false
			}
			f, openErr := fileHeader.Open()
			if openErr != nil {
				response.ValidationFail(c, "Could not read verification photo")
				return req, false
			}
			defer f.Close()
			raw, readErr := io.ReadAll(io.LimitReader(f, maxVerificationImageBytes+1))
			if readErr != nil || len(raw) > maxVerificationImageBytes {
				response.ValidationFail(c, "Verification photo must be 2 MB or smaller")
				return req, false
			}
			mimeType := http.DetectContentType(raw)
			if mimeType != "image/jpeg" && mimeType != "image/png" && mimeType != "image/webp" {
				response.ValidationFail(c, "Verification photo must be a JPEG, PNG, or WebP image")
				return req, false
			}
			req.VerificationDocument = "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(raw)
		} else {
			req.VerificationDocument = strings.TrimSpace(c.PostForm("verification_document"))
		}
		return req, true
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return req, false
	}
	return req, true
}

func (h *Handler) ListPending(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	organizers, err := h.listPending.Execute(c.Request.Context(), userID)
	if err != nil {
		if err == organizer.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		if err == organizer.ErrUnauthorized {
			response.Forbidden(c, "Admin access required")
			return
		}
		response.InternalServerError(c)
		return
	}

	items := make([]organizerdto.OrganizerResponse, 0, len(organizers))
	for _, org := range organizers {
		items = append(items, toOrganizerResponse(org))
	}
	response.OK(c, "Operation successful", items)
}

// Register godoc
// @Summary      Register as an organizer
// @Description  Allows an authenticated user to register as an event organizer
// @Tags         Organizers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body organizerdto.RegisterOrganizerRequest true "Organizer registration details"
// @Success      201 {object} response.SuccessResponse{data=organizerdto.OrganizerResponse} "Organizer registered successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      404 {object} response.ErrorResponse "User not found"
// @Failure      409 {object} response.ErrorResponse "Organizer account already exists"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /organizers/register [post]
func (h *Handler) Register(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	req, ok := bindRegisterRequest(c)
	if !ok {
		return
	}

	if len(req.OrganizationName) < 2 || req.ContactEmail == "" || len(req.ContactPhone) < 7 {
		response.ValidationFail(c, "Organization name, contact email, and contact phone are required")
		return
	}

	if !isAllowedImageDataURL(req.VerificationDocument) {
		response.ValidationFail(c, "A valid JPEG, PNG, or WebP verification photo (max 2 MB) is required")
		return
	}

	input := organizer.RegisterInput{
		UserID:               userID,
		OrganizationName:     req.OrganizationName,
		ContactEmail:         req.ContactEmail,
		ContactPhone:         req.ContactPhone,
		Description:          req.Description,
		Address:              req.Address,
		VerificationDocument: req.VerificationDocument,
	}

	newOrganizer, err := h.register.Execute(c.Request.Context(), input)
	if err != nil {
		if err == organizer.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		if err == organizer.ErrOrganizerAlreadyExists {
			response.Fail(c, http.StatusConflict, "ERROR", "Organizer account already exists")
			return
		}
		log.Printf("organizer.Register error: %v", err)
		response.InternalServerError(c)
		return
	}

	response.Created(c, "Operation successful", toOrganizerResponse(newOrganizer))
}

// GetMyOrganizer godoc
// @Summary      Get my organizer account
// @Description  Returns the authenticated user's organizer account information
// @Tags         Organizers
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.SuccessResponse{data=organizerdto.OrganizerResponse} "Operation successful"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      404 {object} response.ErrorResponse "Organizer account not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /organizers/me [get]
func (h *Handler) GetMyOrganizer(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	org, err := h.getMyOrganizer.Execute(c.Request.Context(), userID)
	if err != nil {
		if err == organizer.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		response.InternalServerError(c)
		return
	}

	response.OK(c, "Operation successful", toOrganizerResponse(org))
}

// GetOrganizer godoc
// @Summary      Get organizer by ID (Admin only)
// @Description  Returns organizer details by ID. Requires admin role.
// @Tags         Organizers
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Organizer ID"
// @Success      200 {object} response.SuccessResponse{data=organizerdto.OrganizerResponse} "Operation successful"
// @Failure      400 {object} response.ErrorResponse "Organizer ID required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Admin access required"
// @Failure      404 {object} response.ErrorResponse "User or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /organizers/{id} [get]
func (h *Handler) GetOrganizer(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	organizerID := c.Param("id")
	if organizerID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Organizer ID required")
		return
	}

	org, err := h.getOrganizer.Execute(c.Request.Context(), userID, organizerID)
	if err != nil {
		if err == organizer.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		if err == organizer.ErrUnauthorized {
			response.Forbidden(c, "Admin access required")
			return
		}
		if err == organizer.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer not found")
			return
		}
		response.InternalServerError(c)
		return
	}

	response.OK(c, "Operation successful", toOrganizerResponse(org))
}

// Update godoc
// @Summary      Update my organizer account
// @Description  Updates the authenticated user's organizer account information
// @Tags         Organizers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body organizerdto.UpdateOrganizerRequest true "Updated organizer details"
// @Success      200 {object} response.SuccessResponse{data=organizerdto.OrganizerResponse} "Operation successful"
// @Failure      400 {object} response.ErrorResponse "Invalid request data"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      404 {object} response.ErrorResponse "Organizer account not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /organizers/me [put]
func (h *Handler) Update(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req organizerdto.UpdateOrganizerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	if req.VerificationDocument != "" && !isAllowedImageDataURL(req.VerificationDocument) {
		response.ValidationFail(c, "Verification photo must be a valid JPEG, PNG, or WebP image (max 2 MB)")
		return
	}

	input := organizer.UpdateInput{
		UserID:               userID,
		OrganizationName:     req.OrganizationName,
		ContactEmail:         req.ContactEmail,
		ContactPhone:         req.ContactPhone,
		Description:          req.Description,
		Address:              req.Address,
		VerificationDocument: req.VerificationDocument,
	}

	updatedOrganizer, err := h.update.Execute(c.Request.Context(), input)
	if err != nil {
		if err == organizer.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		response.InternalServerError(c)
		return
	}

	response.OK(c, "Operation successful", toOrganizerResponse(updatedOrganizer))
}

// Approve godoc
// @Summary      Approve organizer (Admin only)
// @Description  Approves a pending organizer account. Requires admin role.
// @Tags         Organizers
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Organizer ID"
// @Success      200 {object} response.SuccessResponse{data=organizerdto.OrganizerResponse} "Operation successful"
// @Failure      400 {object} response.ErrorResponse "Organizer ID required or cannot approve in current status"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Admin access required"
// @Failure      404 {object} response.ErrorResponse "User or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /organizers/{id}/approve [post]
func (h *Handler) Approve(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	organizerID := c.Param("id")
	if organizerID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Organizer ID required")
		return
	}

	approvedOrganizer, err := h.approve.Execute(c.Request.Context(), userID, organizerID)
	if err != nil {
		if err == organizer.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		if err == organizer.ErrUnauthorized {
			response.Forbidden(c, "Admin access required")
			return
		}
		if err == organizer.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer not found")
			return
		}
		if err == organizerdomain.ErrInvalidVerificationStatus {
			response.Fail(c, http.StatusBadRequest, "ERROR", "Cannot approve organizer in current status")
			return
		}
		response.InternalServerError(c)
		return
	}

	response.OK(c, "Operation successful", toOrganizerResponse(approvedOrganizer))
}

// Reject godoc
// @Summary      Reject organizer (Admin only)
// @Description  Rejects a pending organizer account. Requires admin role.
// @Tags         Organizers
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Organizer ID"
// @Success      200 {object} response.SuccessResponse{data=organizerdto.OrganizerResponse} "Operation successful"
// @Failure      400 {object} response.ErrorResponse "Organizer ID required or cannot reject in current status"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Admin access required"
// @Failure      404 {object} response.ErrorResponse "User or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /organizers/{id}/reject [post]
func (h *Handler) Reject(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	organizerID := c.Param("id")
	if organizerID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Organizer ID required")
		return
	}

	rejectedOrganizer, err := h.reject.Execute(c.Request.Context(), userID, organizerID)
	if err != nil {
		if err == organizer.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		if err == organizer.ErrUnauthorized {
			response.Forbidden(c, "Admin access required")
			return
		}
		if err == organizer.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer not found")
			return
		}
		if err == organizerdomain.ErrInvalidVerificationStatus {
			response.Fail(c, http.StatusBadRequest, "ERROR", "Cannot reject organizer in current status")
			return
		}
		response.InternalServerError(c)
		return
	}

	response.OK(c, "Operation successful", toOrganizerResponse(rejectedOrganizer))
}
