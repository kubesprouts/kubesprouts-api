package project

import (
	"context"
	"errors"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

func TestCreateProjectCreatesNamespace(t *testing.T) {
	client := fake.NewSimpleClientset()
	svc := NewService(client)

	result, err := svc.CreateProject(context.Background(), CreateProjectRequest{
		Name:        "team-a",
		DisplayName: "Team A",
		Description: "dev namespace",
		Labels: map[string]string{
			"env": "dev",
		},
		Annotations: map[string]string{
			"owner": "platform",
		},
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Name != "team-a" {
		t.Fatalf("expected name team-a, got %s", result.Name)
	}

	got, err := client.CoreV1().Namespaces().Get(context.Background(), "team-a", metav1.GetOptions{})
	if err != nil {
		t.Fatalf("failed to get namespace: %v", err)
	}

	if got.Annotations["kubesprouts.io/display-name"] != "Team A" {
		t.Fatalf("display-name annotation not set")
	}
	if got.Annotations["kubesprouts.io/description"] != "dev namespace" {
		t.Fatalf("description annotation not set")
	}
}

func TestCreateProjectReturnsAlreadyExists(t *testing.T) {
	client := fake.NewSimpleClientset(&corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: "team-a",
		},
	})
	svc := NewService(client)

	_, err := svc.CreateProject(context.Background(), CreateProjectRequest{Name: "team-a"})
	if !errors.Is(err, ErrProjectAlreadyExists) {
		t.Fatalf("expected ErrProjectAlreadyExists, got %v", err)
	}
}

func TestCreateProjectReturnsWrappedError(t *testing.T) {
	client := fake.NewSimpleClientset()
	client.PrependReactor("create", "namespaces", func(_ k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewInternalError(errors.New("k8s down"))
	})
	svc := NewService(client)

	_, err := svc.CreateProject(context.Background(), CreateProjectRequest{Name: "team-a"})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestGetProjectReturnsNamespace(t *testing.T) {
	client := fake.NewSimpleClientset(&corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: "team-a",
			Labels: map[string]string{
				"env": "dev",
			},
			Annotations: map[string]string{
				"owner":                       "platform",
				"kubesprouts.io/display-name": "Team A",
				"kubesprouts.io/description":  "Development project",
			},
		},
		Status: corev1.NamespaceStatus{Phase: corev1.NamespaceActive},
	})
	svc := NewService(client)

	result, err := svc.GetProject(context.Background(), "team-a")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Name != "team-a" {
		t.Fatalf("expected name team-a, got %s", result.Name)
	}
	if result.DisplayName != "Team A" {
		t.Fatalf("expected displayName Team A, got %s", result.DisplayName)
	}
	if result.Description != "Development project" {
		t.Fatalf("expected description Development project, got %s", result.Description)
	}
}

func TestGetProjectReturnsNotFound(t *testing.T) {
	client := fake.NewSimpleClientset()
	svc := NewService(client)

	_, err := svc.GetProject(context.Background(), "team-a")
	if !errors.Is(err, ErrProjectNotFound) {
		t.Fatalf("expected ErrProjectNotFound, got %v", err)
	}
}

func TestGetProjectReturnsWrappedError(t *testing.T) {
	client := fake.NewSimpleClientset()
	client.PrependReactor("get", "namespaces", func(_ k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewInternalError(errors.New("k8s down"))
	})
	svc := NewService(client)

	_, err := svc.GetProject(context.Background(), "team-a")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestUpdateProjectUpdatesNamespace(t *testing.T) {
	client := fake.NewSimpleClientset(&corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: "team-a",
			Labels: map[string]string{
				"env": "dev",
			},
			Annotations: map[string]string{
				"owner":                       "platform",
				"kubesprouts.io/display-name": "Old",
			},
		},
		Status: corev1.NamespaceStatus{Phase: corev1.NamespaceActive},
	})
	svc := NewService(client)

	displayName := "Team A"
	description := "Development project"
	result, err := svc.UpdateProject(context.Background(), "team-a", UpdateProjectRequest{
		DisplayName: &displayName,
		Description: &description,
		Labels: map[string]string{
			"env":   "stage",
			"owner": "team-a",
		},
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.DisplayName != "Team A" {
		t.Fatalf("expected displayName Team A, got %s", result.DisplayName)
	}
	if result.Description != "Development project" {
		t.Fatalf("expected description Development project, got %s", result.Description)
	}

	got, err := client.CoreV1().Namespaces().Get(context.Background(), "team-a", metav1.GetOptions{})
	if err != nil {
		t.Fatalf("failed to get namespace: %v", err)
	}

	if got.Labels["env"] != "stage" {
		t.Fatalf("expected env label stage, got %s", got.Labels["env"])
	}
	if got.Annotations["kubesprouts.io/display-name"] != "Team A" {
		t.Fatalf("display-name annotation not updated")
	}
	if got.Annotations["kubesprouts.io/description"] != "Development project" {
		t.Fatalf("description annotation not updated")
	}
}

func TestUpdateProjectClearsDisplayNameWhenEmpty(t *testing.T) {
	client := fake.NewSimpleClientset(&corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: "team-a",
			Annotations: map[string]string{
				"kubesprouts.io/display-name": "Old",
			},
		},
	})
	svc := NewService(client)

	empty := ""
	_, err := svc.UpdateProject(context.Background(), "team-a", UpdateProjectRequest{DisplayName: &empty})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	got, err := client.CoreV1().Namespaces().Get(context.Background(), "team-a", metav1.GetOptions{})
	if err != nil {
		t.Fatalf("failed to get namespace: %v", err)
	}

	if _, exists := got.Annotations["kubesprouts.io/display-name"]; exists {
		t.Fatalf("expected display-name annotation to be removed")
	}
}

func TestUpdateProjectReturnsNotFound(t *testing.T) {
	client := fake.NewSimpleClientset()
	svc := NewService(client)

	displayName := "Team A"
	_, err := svc.UpdateProject(context.Background(), "team-a", UpdateProjectRequest{DisplayName: &displayName})
	if !errors.Is(err, ErrProjectNotFound) {
		t.Fatalf("expected ErrProjectNotFound, got %v", err)
	}
}

func TestUpdateProjectReturnsWrappedError(t *testing.T) {
	client := fake.NewSimpleClientset(&corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: "team-a"},
	})
	client.PrependReactor("update", "namespaces", func(_ k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewInternalError(errors.New("k8s down"))
	})
	svc := NewService(client)

	displayName := "Team A"
	_, err := svc.UpdateProject(context.Background(), "team-a", UpdateProjectRequest{DisplayName: &displayName})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestDeleteProjectDeletesNamespace(t *testing.T) {
	client := fake.NewSimpleClientset(&corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: "team-a",
		},
	})
	svc := NewService(client)

	if err := svc.DeleteProject(context.Background(), "team-a"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err := client.CoreV1().Namespaces().Get(context.Background(), "team-a", metav1.GetOptions{})
	if !apierrors.IsNotFound(err) {
		t.Fatalf("expected namespace to be deleted, got err %v", err)
	}
}

func TestDeleteProjectReturnsNotFound(t *testing.T) {
	client := fake.NewSimpleClientset()
	svc := NewService(client)

	err := svc.DeleteProject(context.Background(), "team-a")
	if !errors.Is(err, ErrProjectNotFound) {
		t.Fatalf("expected ErrProjectNotFound, got %v", err)
	}
}

func TestDeleteProjectReturnsWrappedError(t *testing.T) {
	client := fake.NewSimpleClientset()
	client.PrependReactor("delete", "namespaces", func(_ k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewInternalError(errors.New("k8s down"))
	})
	svc := NewService(client)

	err := svc.DeleteProject(context.Background(), "team-a")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}
