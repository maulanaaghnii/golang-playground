package main

import (
	deliveryHttp "inventory-api/internal/delivery/http"
	"inventory-api/internal/delivery/http/handler"
	"inventory-api/internal/repository"
	"inventory-api/internal/service"
	"log"
	"net/http"
)

func main() {
	repo := repository.NewInventoryRepo()
	svc := service.NewInventoryService(repo)
	h := handler.NewInventoryHandler(svc)

	router := deliveryHttp.NewRouter(h)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
