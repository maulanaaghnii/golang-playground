package repository

import "inventory-api/internal/domain"

type PurchaseRepository interface {
	Create(p *domain.Purchase) error
	GetByID(id int64) (*domain.Purchase, error)
	Update(p *domain)
}
