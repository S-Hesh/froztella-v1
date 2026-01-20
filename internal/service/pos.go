package service

import (
	"database/sql"
	"fmt"
	"sync"
	"time"
)

type POSService struct {
	db *sql.DB
	mu sync.Mutex // Prevents race conditions
}

func NewPOSService(db *sql.DB) *POSService {
	return &POSService{db: db}
}

type CheckoutItem struct {
	ProductID int `json:"product_id"`
	Qty       int `json:"qty"`
}

func (s *POSService) ProcessSale(items []CheckoutItem, totalCents int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1. START TRANSACTION
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// --- TIME FIX: Use RFC3339 (Includes +05:30 Offset) ---
	// Example Output: "2026-01-20T10:00:00+05:30"
	// This forces the browser to recognize the local time accurately.
	cleanTime := time.Now().Format(time.RFC3339)

	// 2. CHECK STOCK & DEDUCT INGREDIENTS
	for _, item := range items {
		// A. Get Recipe
		rows, err := tx.Query("SELECT material_id, qty_needed FROM recipes WHERE product_id = ?", item.ProductID)
		if err != nil {
			return fmt.Errorf("failed to fetch recipe: %w", err)
		}

		type ingredient struct {
			matID int
			qty   int
		}
		var recipe []ingredient
		for rows.Next() {
			var i ingredient
			rows.Scan(&i.matID, &i.qty)
			recipe = append(recipe, i)
		}
		rows.Close()

		// B. Deduct
		for _, ing := range recipe {
			totalNeeded := ing.qty * item.Qty

			var currentStock int
			var matName string
			err = tx.QueryRow("SELECT name, current_stock FROM raw_materials WHERE id = ?", ing.matID).Scan(&matName, &currentStock)
			if err != nil {
				return fmt.Errorf("material not found: ID %d", ing.matID)
			}

			if currentStock < totalNeeded {
				return fmt.Errorf("OUT OF STOCK: %s (Need %d, Have %d)", matName, totalNeeded, currentStock)
			}

			_, err = tx.Exec("UPDATE raw_materials SET current_stock = current_stock - ? WHERE id = ?", totalNeeded, ing.matID)
			if err != nil {
				return fmt.Errorf("failed to update stock: %w", err)
			}

			// LOG IT (With Offset)
			_, err = tx.Exec("INSERT INTO stock_logs (material_id, change_amount, reason_code, note, created_at) VALUES (?, ?, ?, ?, ?)",
				ing.matID, -totalNeeded, "SALE", fmt.Sprintf("Sold Product ID %d", item.ProductID), cleanTime)
			if err != nil {
				return err
			}
		}
	}

	// 3. RECORD TRANSACTION (With Offset)
	res, err := tx.Exec("INSERT INTO transactions (total_amount_cents, created_at) VALUES (?, ?)", totalCents, cleanTime)
	if err != nil {
		return fmt.Errorf("failed to save transaction: %w", err)
	}
	transID, _ := res.LastInsertId()

	// 4. RECORD ITEMS
	stmt, _ := tx.Prepare("INSERT INTO transaction_items (transaction_id, product_id, product_name_snapshot, quantity, price_at_sale_cents) VALUES (?, ?, ?, ?, ?)")
	for _, item := range items {
		var name string
		var price int
		s.db.QueryRow("SELECT name, price_cents FROM products WHERE id = ?", item.ProductID).Scan(&name, &price)
		stmt.Exec(transID, item.ProductID, name, item.Qty, price)
	}
	defer stmt.Close()

	return tx.Commit()
}