package project

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation"
)

type projectService interface {
	CreateProject(ctx context.Context, req CreateProjectRequest) (*CreateProjectResponse, error)
}

type Handler struct {
	service projectService
}

func NewHandler(service projectService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Message: "invalid request body"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	req.Description = strings.TrimSpace(req.Description)

	if err := validateCreateProjectRequest(req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Message: err.Error()})
		return
	}

	result, err := h.service.CreateProject(r.Context(), req)
	if err != nil {
		if errors.Is(err, ErrProjectAlreadyExists) {
			writeJSON(w, http.StatusConflict, ErrorResponse{Message: ErrProjectAlreadyExists.Error()})
			return
		}

		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Message: "failed to create project"})
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

func validateCreateProjectRequest(req CreateProjectRequest) error {
	if req.Name == "" {
		return errors.New("name is required")
	}

	validationErrors := validation.IsDNS1123Label(req.Name)
	if len(validationErrors) > 0 {
		return errors.New("name must be a valid DNS-1123 label")
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
