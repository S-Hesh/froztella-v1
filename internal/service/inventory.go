package service

import (
	"database/sql"
	"fmt"
	"froztella/internal/domain"
	"time"
)

type InventoryService struct {
	db *sql.DB
}

func NewInventoryService(db *sql.DB) *InventoryService {
	return &InventoryService{db: db}
}

// --- SUPPLIER ---

func (s *InventoryService) AddSupplier(name, contact string) (int64, error) {
	result, err := s.db.Exec("INSERT INTO suppliers (name, contact_info) VALUES (?, ?)", name, contact)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *InventoryService) UpdateSupplier(id int, name, contact string) error {
	_, err := s.db.Exec("UPDATE suppliers SET name = ?, contact_info = ? WHERE id = ?", name, contact, id)
	return err
}

func (s *InventoryService) GetSuppliers() ([]domain.Supplier, error) {
	rows, err := s.db.Query("SELECT id, name, contact_info FROM suppliers")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var suppliers []domain.Supplier
	for rows.Next() {
		var sup domain.Supplier
		if err := rows.Scan(&sup.ID, &sup.Name, &sup.ContactInfo); err != nil {
			return nil, err
		}
		suppliers = append(suppliers, sup)
	}
	return suppliers, nil
}

// --- RAW MATERIALS ---

func (s *InventoryService) AddRawMaterial(supplierID int, name, unit string, reorderLevel int) (int64, error) {
	result, err := s.db.Exec("INSERT INTO raw_materials (supplier_id, name, unit, reorder_level, current_stock) VALUES (?, ?, ?, ?, 0)", supplierID, name, unit, reorderLevel)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *InventoryService) GetRawMaterials() ([]domain.RawMaterial, error) {
	query := `
		SELECT r.id, r.supplier_id, s.name, r.name, r.unit, r.current_stock, r.reorder_level 
		FROM raw_materials r
		LEFT JOIN suppliers s ON r.supplier_id = s.id
	`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var materials []domain.RawMaterial
	for rows.Next() {
		var m domain.RawMaterial
		var supName string
		if err := rows.Scan(&m.ID, &m.SupplierID, &supName, &m.Name, &m.Unit, &m.CurrentStock, &m.ReorderLevel); err != nil {
			return nil, err
		}
		materials = append(materials, m)
	}
	return materials, nil
}

// --- STOCK MANAGEMENT ---

func (s *InventoryService) ReceiveStock(materialID, qty, supplierID, costCents int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Update Stock Level
	_, err = tx.Exec("UPDATE raw_materials SET current_stock = current_stock + ? WHERE id = ?", qty, materialID)
	if err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}

	// 2. Create Audit Log (WITH RFC3339 TIME FIX)
	// Includes offset (e.g. +05:30) to guarantee correct local time display.
	cleanTime := time.Now().Format(time.RFC3339)

	_, err = tx.Exec(`
		INSERT INTO stock_logs (material_id, change_amount, reason_code, note, supplier_id, cost_cents, created_at) 
		VALUES (?, ?, 'PURCHASE', 'Manual Stock In', ?, ?, ?)
	`, materialID, qty, supplierID, costCents, cleanTime)

	if err != nil {
		return fmt.Errorf("failed to create log: %w", err)
	}

	return tx.Commit()
}
