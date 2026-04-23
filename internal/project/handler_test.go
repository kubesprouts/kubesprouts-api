package project

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

type fakeProjectService struct {
	createFn func(ctx context.Context, req CreateProjectRequest) (*CreateProjectResponse, error)
	getFn    func(ctx context.Context, name string) (*GetProjectResponse, error)
	updateFn func(ctx context.Context, name string, req UpdateProjectRequest) (*UpdateProjectResponse, error)
	deleteFn func(ctx context.Context, name string) error
}

func (f fakeProjectService) CreateProject(ctx context.Context, req CreateProjectRequest) (*CreateProjectResponse, error) {
	return f.createFn(ctx, req)
}

func (f fakeProjectService) GetProject(ctx context.Context, name string) (*GetProjectResponse, error) {
	if f.getFn == nil {
		return nil, nil
	}

	return f.getFn(ctx, name)
}

func (f fakeProjectService) UpdateProject(ctx context.Context, name string, req UpdateProjectRequest) (*UpdateProjectResponse, error) {
	if f.updateFn == nil {
		return nil, nil
	}

	return f.updateFn(ctx, name, req)
}

func (f fakeProjectService) DeleteProject(ctx context.Context, name string) error {
	if f.deleteFn == nil {
		return nil
	}

	return f.deleteFn(ctx, name)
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

func TestGetProjectReturns200(t *testing.T) {
	h := NewHandler(fakeProjectService{
		getFn: func(_ context.Context, name string) (*GetProjectResponse, error) {
			if name != "demo" {
				t.Fatalf("expected demo, got %s", name)
			}
			return &GetProjectResponse{Name: name, Status: "Active"}, nil
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/demo", nil)
	req = withProjectName(req, "demo")
	w := httptest.NewRecorder()

	h.GetProject(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestGetProjectReturns400WhenNameInvalid(t *testing.T) {
	h := NewHandler(fakeProjectService{
		getFn: func(_ context.Context, _ string) (*GetProjectResponse, error) {
			t.Fatalf("get should not be called")
			return nil, nil
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/Invalid_Name", nil)
	req = withProjectName(req, "Invalid_Name")
	w := httptest.NewRecorder()

	h.GetProject(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGetProjectReturns404WhenNotFound(t *testing.T) {
	h := NewHandler(fakeProjectService{
		getFn: func(_ context.Context, _ string) (*GetProjectResponse, error) {
			return nil, ErrProjectNotFound
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/demo", nil)
	req = withProjectName(req, "demo")
	w := httptest.NewRecorder()

	h.GetProject(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestGetProjectReturns500OnUnexpectedError(t *testing.T) {
	h := NewHandler(fakeProjectService{
		getFn: func(_ context.Context, _ string) (*GetProjectResponse, error) {
			return nil, errors.New("boom")
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/demo", nil)
	req = withProjectName(req, "demo")
	w := httptest.NewRecorder()

	h.GetProject(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestUpdateProjectReturns200(t *testing.T) {
	h := NewHandler(fakeProjectService{
		updateFn: func(_ context.Context, name string, req UpdateProjectRequest) (*UpdateProjectResponse, error) {
			if name != "demo" {
				t.Fatalf("expected demo, got %s", name)
			}
			if req.DisplayName == nil || *req.DisplayName != "Team A" {
				t.Fatalf("expected trimmed displayName Team A")
			}
			return &UpdateProjectResponse{Name: name, DisplayName: "Team A", Status: "Active"}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/projects/demo", bytes.NewBufferString(`{"displayName":"  Team A  "}`))
	req = withProjectName(req, "demo")
	w := httptest.NewRecorder()

	h.UpdateProject(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestUpdateProjectReturns400WhenNameInvalid(t *testing.T) {
	h := NewHandler(fakeProjectService{
		updateFn: func(_ context.Context, _ string, _ UpdateProjectRequest) (*UpdateProjectResponse, error) {
			t.Fatalf("update should not be called")
			return nil, nil
		},
	})

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/projects/Invalid_Name", bytes.NewBufferString(`{"displayName":"Team A"}`))
	req = withProjectName(req, "Invalid_Name")
	w := httptest.NewRecorder()

	h.UpdateProject(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUpdateProjectReturns400WhenNoFields(t *testing.T) {
	h := NewHandler(fakeProjectService{
		updateFn: func(_ context.Context, _ string, _ UpdateProjectRequest) (*UpdateProjectResponse, error) {
			t.Fatalf("update should not be called")
			return nil, nil
		},
	})

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/projects/demo", bytes.NewBufferString(`{}`))
	req = withProjectName(req, "demo")
	w := httptest.NewRecorder()

	h.UpdateProject(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUpdateProjectReturns404WhenNotFound(t *testing.T) {
	h := NewHandler(fakeProjectService{
		updateFn: func(_ context.Context, _ string, _ UpdateProjectRequest) (*UpdateProjectResponse, error) {
			return nil, ErrProjectNotFound
		},
	})

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/projects/demo", bytes.NewBufferString(`{"displayName":"Team A"}`))
	req = withProjectName(req, "demo")
	w := httptest.NewRecorder()

	h.UpdateProject(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestUpdateProjectReturns500OnUnexpectedError(t *testing.T) {
	h := NewHandler(fakeProjectService{
		updateFn: func(_ context.Context, _ string, _ UpdateProjectRequest) (*UpdateProjectResponse, error) {
			return nil, errors.New("boom")
		},
	})

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/projects/demo", bytes.NewBufferString(`{"displayName":"Team A"}`))
	req = withProjectName(req, "demo")
	w := httptest.NewRecorder()

	h.UpdateProject(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestDeleteProjectReturns204(t *testing.T) {
	h := NewHandler(fakeProjectService{
		deleteFn: func(_ context.Context, name string) error {
			if name != "demo" {
				t.Fatalf("expected demo, got %s", name)
			}
			return nil
		},
	})

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/projects/demo", nil)
	req = withProjectName(req, "demo")
	w := httptest.NewRecorder()

	h.DeleteProject(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, w.Code)
	}
}

func TestDeleteProjectReturns400WhenNameInvalid(t *testing.T) {
	h := NewHandler(fakeProjectService{
		deleteFn: func(_ context.Context, _ string) error {
			t.Fatalf("delete should not be called")
			return nil
		},
	})

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/projects/Invalid_Name", nil)
	req = withProjectName(req, "Invalid_Name")
	w := httptest.NewRecorder()

	h.DeleteProject(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestDeleteProjectReturns404WhenNotFound(t *testing.T) {
	h := NewHandler(fakeProjectService{
		deleteFn: func(_ context.Context, _ string) error {
			return ErrProjectNotFound
		},
	})

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/projects/demo", nil)
	req = withProjectName(req, "demo")
	w := httptest.NewRecorder()

	h.DeleteProject(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestDeleteProjectReturns500OnUnexpectedError(t *testing.T) {
	h := NewHandler(fakeProjectService{
		deleteFn: func(_ context.Context, _ string) error {
			return errors.New("boom")
		},
	})

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/projects/demo", nil)
	req = withProjectName(req, "demo")
	w := httptest.NewRecorder()

	h.DeleteProject(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func withProjectName(r *http.Request, name string) *http.Request {
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("name", name)

	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, routeCtx))
}
