package project

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeProjectService struct {
	createFn func(ctx context.Context, req CreateProjectRequest) (*CreateProjectResponse, error)
}

func (f fakeProjectService) CreateProject(ctx context.Context, req CreateProjectRequest) (*CreateProjectResponse, error) {
	return f.createFn(ctx, req)
}

func TestCreateProjectReturns201(t *testing.T) {
	h := NewHandler(fakeProjectService{
		createFn: func(_ context.Context, req CreateProjectRequest) (*CreateProjectResponse, error) {
			return &CreateProjectResponse{
				Name:   req.Name,
				Status: "Active",
			}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewBufferString(`{"name":"demo"}`))
	w := httptest.NewRecorder()

	h.CreateProject(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestCreateProjectReturns400WhenNameInvalid(t *testing.T) {
	h := NewHandler(fakeProjectService{
		createFn: func(_ context.Context, req CreateProjectRequest) (*CreateProjectResponse, error) {
			return &CreateProjectResponse{Name: req.Name, Status: "Active"}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewBufferString(`{"name":"Invalid_Name"}`))
	w := httptest.NewRecorder()

	h.CreateProject(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCreateProjectReturns409WhenProjectExists(t *testing.T) {
	h := NewHandler(fakeProjectService{
		createFn: func(_ context.Context, _ CreateProjectRequest) (*CreateProjectResponse, error) {
			return nil, ErrProjectAlreadyExists
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewBufferString(`{"name":"demo"}`))
	w := httptest.NewRecorder()

	h.CreateProject(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, w.Code)
	}
}

func TestCreateProjectReturns500OnUnexpectedError(t *testing.T) {
	h := NewHandler(fakeProjectService{
		createFn: func(_ context.Context, _ CreateProjectRequest) (*CreateProjectResponse, error) {
			return nil, errors.New("boom")
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewBufferString(`{"name":"demo"}`))
	w := httptest.NewRecorder()

	h.CreateProject(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}
