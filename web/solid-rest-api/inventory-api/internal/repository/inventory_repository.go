package repository

import (
	"errors"
	"inventory-api/internal/domain"
)

type inventoryRepo struct {
	data []domain.Inventory
}
type InventoryRepository interface {
	GetAll() ([]domain.Inventory, error)
	GetByID(id int64) (*domain.Inventory, error)
	Create(inv *domain.Inventory) error
	Update(inv *domain.Inventory) error
	Delete(id int64) error
}

func NewInventoryRepo() InventoryRepository {
	return &inventoryRepo{}
}

func (r *inventoryRepo) GetAll() ([]domain.Inventory, error) {
	return r.data, nil
}

func (r *inventoryRepo) GetByID(id int64) (*domain.Inventory, error) {
	for _, v := range r.data {
		if v.ID == id {
			return &v, nil
		}
	}
	return nil, errors.New("not found")
}

func (r *inventoryRepo) Create(inv *domain.Inventory) error {
	r.data = append(r.data, *inv)
	return nil
}

func (r *inventoryRepo) Update(inv *domain.Inventory) error {
	for i, v := range r.data {
		if v.ID == inv.ID {
			r.data[i] = *inv
			return nil
		}
	}
	return errors.New("not found")
}

func (r *inventoryRepo) Delete(id int64) error {
	for i, v := range r.data {
		if v.ID == id {
			r.data = append(r.data[:i], r.data[i+1:]...)
			return nil
		}
	}
	return errors.New("not found")
}
