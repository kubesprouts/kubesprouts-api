package project

import (
	"context"
	"errors"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

var ErrProjectAlreadyExists = errors.New("project already exists")
var ErrProjectNotFound = errors.New("project not found")

type Service struct {
	clientset kubernetes.Interface
}

func NewService(clientset kubernetes.Interface) *Service {
	return &Service{
		clientset: clientset,
	}
}

func (s *Service) CreateProject(ctx context.Context, req CreateProjectRequest) (*CreateProjectResponse, error) {
	ns := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: req.Name,
		},
	}

	labels := cloneStringMap(req.Labels)
	annotations := cloneStringMap(req.Annotations)

	if req.DisplayName != "" {
		annotations["kubesprouts.io/display-name"] = req.DisplayName
	}
	if req.Description != "" {
		annotations["kubesprouts.io/description"] = req.Description
	}

	if len(labels) > 0 {
		ns.Labels = labels
	}
	if len(annotations) > 0 {
		ns.Annotations = annotations
	}

	created, err := s.clientset.CoreV1().Namespaces().Create(ctx, ns, metav1.CreateOptions{})
	if err != nil {
		if apierrors.IsAlreadyExists(err) {
			return nil, ErrProjectAlreadyExists
		}

		return nil, fmt.Errorf("create namespace: %w", err)
	}

	return &CreateProjectResponse{
		Name:        created.Name,
		DisplayName: created.Annotations["kubesprouts.io/display-name"],
		Description: created.Annotations["kubesprouts.io/description"],
		Labels:      created.Labels,
		Annotations: created.Annotations,
		Status:      string(created.Status.Phase),
	}, nil
}

func (s *Service) UpdateProject(ctx context.Context, name string, req UpdateProjectRequest) (*UpdateProjectResponse, error) {
	ns, err := s.clientset.CoreV1().Namespaces().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil, ErrProjectNotFound
		}

		return nil, fmt.Errorf("get namespace: %w", err)
	}

	ns = ns.DeepCopy()

	if req.Labels != nil {
		ns.Labels = cloneStringMap(req.Labels)
	}
	if req.Annotations != nil {
		ns.Annotations = cloneStringMap(req.Annotations)
	}
	if req.DisplayName != nil || req.Description != nil {
		if ns.Annotations == nil {
			ns.Annotations = map[string]string{}
		}
	}
	if req.DisplayName != nil {
		if *req.DisplayName == "" {
			delete(ns.Annotations, "kubesprouts.io/display-name")
		} else {
			ns.Annotations["kubesprouts.io/display-name"] = *req.DisplayName
		}
	}
	if req.Description != nil {
		if *req.Description == "" {
			delete(ns.Annotations, "kubesprouts.io/description")
		} else {
			ns.Annotations["kubesprouts.io/description"] = *req.Description
		}
	}

	updated, err := s.clientset.CoreV1().Namespaces().Update(ctx, ns, metav1.UpdateOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil, ErrProjectNotFound
		}

		return nil, fmt.Errorf("update namespace: %w", err)
	}

	return &UpdateProjectResponse{
		Name:        updated.Name,
		DisplayName: updated.Annotations["kubesprouts.io/display-name"],
		Description: updated.Annotations["kubesprouts.io/description"],
		Labels:      updated.Labels,
		Annotations: updated.Annotations,
		Status:      string(updated.Status.Phase),
	}, nil
}

func (s *Service) GetProject(ctx context.Context, name string) (*GetProjectResponse, error) {
	ns, err := s.clientset.CoreV1().Namespaces().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil, ErrProjectNotFound
		}

		return nil, fmt.Errorf("get namespace: %w", err)
	}

	return &GetProjectResponse{
		Name:        ns.Name,
		DisplayName: ns.Annotations["kubesprouts.io/display-name"],
		Description: ns.Annotations["kubesprouts.io/description"],
		Labels:      ns.Labels,
		Annotations: ns.Annotations,
		Status:      string(ns.Status.Phase),
	}, nil
}

func (s *Service) DeleteProject(ctx context.Context, name string) error {
	err := s.clientset.CoreV1().Namespaces().Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return ErrProjectNotFound
		}

		return fmt.Errorf("delete namespace: %w", err)
	}

	return nil
}

func cloneStringMap(src map[string]string) map[string]string {
	if len(src) == 0 {
		return map[string]string{}
	}

	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}

	return dst
}
