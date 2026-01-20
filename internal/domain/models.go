package domain

import (
	"time"
)

// 1. Supplier
type Supplier struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	ContactInfo string    `json:"contact_info"`
	CreatedAt   time.Time `json:"created_at"`
}

// 2. RawMaterial (Inventory)
type RawMaterial struct {
	ID           int    `json:"id"`
	SupplierID   int    `json:"supplier_id"`
	Name         string `json:"name"`
	Unit         string `json:"unit"`          // e.g., "ml", "g", "count"
	CurrentStock int    `json:"current_stock"` // Stored in base units
	ReorderLevel int    `json:"reorder_level"`
}

// 3. Product (Menu Item)
type Product struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	PriceCents  int    `json:"price_cents"` // $5.00 -> 500
	IsActive    bool   `json:"is_active"`
}

// 4. Recipe (The Formula)
type RecipeItem struct {
	ProductID     int    `json:"product_id"`
	RawMaterialID int    `json:"raw_material_id"`
	MaterialName  string `json:"material_name"` // Joined from raw_materials table
	QtyNeeded     int    `json:"qty_needed"`
}

// 5. Transaction (Sales)
type Transaction struct {
	ID               int               `json:"id"`
	TotalAmountCents int               `json:"total_amount_cents"`
	PaymentMethod    string            `json:"payment_method"`
	CreatedAt        time.Time         `json:"created_at"`
	Items            []TransactionItem `json:"items"` // Nested items for the receipt
}

type TransactionItem struct {
	ID                  int    `json:"id"`
	TransactionID       int    `json:"transaction_id"`
	ProductID           int    `json:"product_id"`
	ProductNameSnapshot string `json:"product_name_snapshot"`
	Quantity            int    `json:"quantity"`
	PriceAtSaleCents    int    `json:"price_at_sale_cents"`
}

// 6. Stock Log (The Audit Trail)
type StockLog struct {
	ID           int       `json:"id"`
	MaterialID   int       `json:"material_id"`
	ChangeAmount int       `json:"change_amount"` // +500 or -50
	ReasonCode   string    `json:"reason_code"`   // 'SALE', 'WASTE', 'CORRECTION'
	Note         string    `json:"note"`
	CreatedAt    time.Time `json:"created_at"`
}