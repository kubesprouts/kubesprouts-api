package project

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"k8s.io/apimachinery/pkg/util/validation"
)

type projectService interface {
	CreateProject(ctx context.Context, req CreateProjectRequest) (*CreateProjectResponse, error)
	GetProject(ctx context.Context, name string) (*GetProjectResponse, error)
	UpdateProject(ctx context.Context, name string, req UpdateProjectRequest) (*UpdateProjectResponse, error)
	DeleteProject(ctx context.Context, name string) error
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

	if err := validateProjectName(req.Name); err != nil {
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

func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	name := strings.TrimSpace(chi.URLParam(r, "name"))
	if err := validateProjectName(name); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Message: err.Error()})
		return
	}

	var req UpdateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Message: "invalid request body"})
		return
	}

	req.DisplayName = trimOptionalString(req.DisplayName)
	req.Description = trimOptionalString(req.Description)

	if !hasUpdateFields(req) {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Message: "at least one field must be provided"})
		return
	}

	result, err := h.service.UpdateProject(r.Context(), name, req)
	if err != nil {
		if errors.Is(err, ErrProjectNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Message: ErrProjectNotFound.Error()})
			return
		}

		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Message: "failed to update project"})
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) GetProject(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(chi.URLParam(r, "name"))

	if err := validateProjectName(name); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Message: err.Error()})
		return
	}

	result, err := h.service.GetProject(r.Context(), name)
	if err != nil {
		if errors.Is(err, ErrProjectNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Message: ErrProjectNotFound.Error()})
			return
		}

		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Message: "failed to get project"})
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(chi.URLParam(r, "name"))

	if err := validateProjectName(name); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Message: err.Error()})
		return
	}

	if err := h.service.DeleteProject(r.Context(), name); err != nil {
		if errors.Is(err, ErrProjectNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Message: ErrProjectNotFound.Error()})
			return
		}

		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Message: "failed to delete project"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func hasUpdateFields(req UpdateProjectRequest) bool {
	return req.DisplayName != nil || req.Description != nil || req.Labels != nil || req.Annotations != nil
}

func trimOptionalString(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	return &trimmed
}

func validateProjectName(name string) error {
	if name == "" {
		return errors.New("name is required")
	}

	validationErrors := validation.IsDNS1123Label(name)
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
