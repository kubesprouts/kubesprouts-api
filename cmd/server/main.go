package main

import (
	"log"
	"net/http"
	"os"

	"github.com/kubesprouts/kubesprouts-api/internal/api"
	"github.com/kubesprouts/kubesprouts-api/internal/kube"
	"github.com/kubesprouts/kubesprouts-api/internal/project"
)

func main() {
	kubeClient, err := kube.NewClientset()
	if err != nil {
		log.Fatalf("failed to initialize kubernetes client: %v", err)
	}

	projectService := project.NewService(kubeClient)
	projectHandler := project.NewHandler(projectService)
	router := api.NewRouter(projectHandler)

	addr := os.Getenv("SERVER_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
