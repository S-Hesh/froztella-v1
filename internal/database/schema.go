package database

import (
	"fmt"
)

func (d *DB) InitSchema() error {
	schema := `
	-- 1. SUPPLIERS
	CREATE TABLE IF NOT EXISTS suppliers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		contact_info TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	-- 2. RAW MATERIALS (Ingredients)
	CREATE TABLE IF NOT EXISTS raw_materials (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		supplier_id INTEGER,
		name TEXT NOT NULL,
		unit TEXT NOT NULL, -- 'g', 'ml', 'unit'
		current_stock INTEGER DEFAULT 0,
		reorder_level INTEGER DEFAULT 100,
		FOREIGN KEY(supplier_id) REFERENCES suppliers(id) ON DELETE SET NULL
	);

	-- 3. PRODUCTS (Menu Items)
	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		category TEXT NOT NULL,
		price_cents INTEGER NOT NULL,
		is_active BOOLEAN DEFAULT 1
	);

	-- 4. RECIPES
	CREATE TABLE IF NOT EXISTS recipes (
		product_id INTEGER,
		material_id INTEGER,
		qty_needed INTEGER NOT NULL,
		PRIMARY KEY (product_id, material_id),
		FOREIGN KEY(product_id) REFERENCES products(id) ON DELETE CASCADE,
		FOREIGN KEY(material_id) REFERENCES raw_materials(id) ON DELETE RESTRICT
	);

	-- 5. TRANSACTIONS
	CREATE TABLE IF NOT EXISTS transactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		total_amount_cents INTEGER NOT NULL,
		payment_method TEXT DEFAULT 'CASH',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	-- 6. TRANSACTION ITEMS
	CREATE TABLE IF NOT EXISTS transaction_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		transaction_id INTEGER,
		product_id INTEGER,
		product_name_snapshot TEXT NOT NULL,
		quantity INTEGER NOT NULL,
		price_at_sale_cents INTEGER NOT NULL,
		FOREIGN KEY(transaction_id) REFERENCES transactions(id) ON DELETE CASCADE
	);

	-- 7. STOCK LOGS (Updated for V1.0)
	CREATE TABLE IF NOT EXISTS stock_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		material_id INTEGER,
		change_amount INTEGER NOT NULL,
		reason_code TEXT NOT NULL, 
		note TEXT,
		supplier_id INTEGER,            -- NEW COLUMN
		cost_cents INTEGER DEFAULT 0,   -- NEW COLUMN
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(material_id) REFERENCES raw_materials(id),
		FOREIGN KEY(supplier_id) REFERENCES suppliers(id)
	);
	`

	_, err := d.Conn.Exec(schema)
	if err != nil {
		return fmt.Errorf("schema migration failed: %w", err)
	}
	return nil
}