package main

import (
	"log"
	"os"
	"path/filepath"

	"deflow/backend/internal/api"
	"deflow/backend/internal/store"
	"deflow/backend/internal/workflow"
)

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	dataPath := os.Getenv("DEFLOW_DATA_PATH")
	if dataPath == "" {
		dataPath = filepath.Join("..", "data", "deflow.store.json")
	}

	repo, err := store.NewFileStore(dataPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}

	service := workflow.NewService(repo)
	router := api.NewRouter(service)

	if err := router.Run(addr); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
