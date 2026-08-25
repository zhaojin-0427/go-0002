package main

import (
	"log"
	"net/http"
	"os"

	"seed-germination-inspection/internal/app"
	"seed-germination-inspection/internal/domain"
	"seed-germination-inspection/internal/filedb"
	"seed-germination-inspection/internal/httpapi"
	"seed-germination-inspection/internal/memory"
)

type repository interface {
	domain.BatchRepository
	Close() error
}

type memoryRepository struct {
	*memory.Repository
}

func (memoryRepository) Close() error { return nil }

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	repo, err := openRepository()
	if err != nil {
		log.Fatal(err)
	}
	defer repo.Close()
	service := app.NewService(repo, app.SystemClock{})
	log.Printf("seed germination inspection service listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, httpapi.NewServer(service)))
}

func openRepository() (repository, error) {
	switch os.Getenv("STORAGE_DRIVER") {
	case "memory":
		return memoryRepository{Repository: memory.NewRepository()}, nil
	default:
		dbPath := os.Getenv("DATABASE_PATH")
		if dbPath == "" {
			dbPath = "seed_germination.db"
		}
		return filedb.Open(dbPath)
	}
}

var _ domain.BatchRepository = memoryRepository{}
var _ repository = memoryRepository{}
