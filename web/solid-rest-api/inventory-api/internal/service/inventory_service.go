package service

import (
	"inventory-api/internal/domain"
	"inventory-api/internal/repository"
	"time"
)

type InventoryService interface {
	GetAll() ([]domain.Inventory, error)
	Create(inv *domain.Inventory) error
	GetByID(id int64) (*domain.Inventory, error)
}

type inventoryService struct {
	repo repository.InventoryRepository
}

func NewInventoryService(r repository.InventoryRepository) InventoryService {
	return &inventoryService{repo: r}
}

func (s *inventoryService) GetAll() ([]domain.Inventory, error) {
	return s.repo.GetAll()
}

func (s *inventoryService) GetByID(id int64) (*domain.Inventory, error) {
	return s.repo.GetByID(id)
}

func (s *inventoryService) Create(inv *domain.Inventory) error {
	inv.CreatedAt = time.Now()
	inv.UpdatedAt = time.Now()
	return s.repo.Create(inv)
}
