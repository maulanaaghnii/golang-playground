package domain

import "time"

type PurchaseStatus string

const (
	PurchaseDraft    PurchaseStatus = "DRAFT"
	PurchaseApproved PurchaseStatus = "APPROVED"
	PurchaseReceived PurchaseStatus = "RECEIVED"
)

type PurchaseItem struct {
	InventoryID int64   `json:"inventory_id"`
	Qty         int     `json:"qty"`
	Price       float64 `json:"price"`
}

type Purchase struct {
	ID        int64          `json:"id"`
	Supplier  string         `json:"supplier"`
	Status    PurchaseStatus `json:"status"`
	Items     []PurchaseItem `json:"items"`
	CreatedAt time.Time      `json:"created_at"`
}
