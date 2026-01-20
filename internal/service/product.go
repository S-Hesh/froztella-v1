package service

import (
	"database/sql"
	"fmt"
	"froztella/internal/domain"
)

type ProductService struct {
	db *sql.DB
}

func NewProductService(db *sql.DB) *ProductService {
	return &ProductService{db: db}
}

// 1. CREATE PRODUCT (The Menu Item)
func (s *ProductService) AddProduct(name, category string, priceCents int) (int64, error) {
	query := `INSERT INTO products (name, category, price_cents) VALUES (?, ?, ?)`
	result, err := s.db.Exec(query, name, category, priceCents)
	if err != nil {
		return 0, fmt.Errorf("failed to add product: %w", err)
	}
	return result.LastInsertId()
}

// UPDATE GetProducts to only show Active items
func (s *ProductService) GetProducts() ([]domain.Product, error) {
	// Added: WHERE is_active = 1
	query := `SELECT id, name, category, price_cents, is_active FROM products WHERE is_active = 1 ORDER BY category, name`
	rows, err := s.db.Query(query)
	// ... (rest of the function is the same)
    if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.PriceCents, &p.IsActive); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}


// 3. SAVE RECIPE ITEM (Linking Ingredient to Product)
func (s *ProductService) SaveRecipeItem(productID, materialID, qty int) error {
	// Upsert: If exists, update quantity. If new, insert.
	query := `
		INSERT INTO recipes (product_id, material_id, qty_needed) 
		VALUES (?, ?, ?)
		ON CONFLICT(product_id, material_id) 
		DO UPDATE SET qty_needed = excluded.qty_needed
	`
	_, err := s.db.Exec(query, productID, materialID, qty)
	if err != nil {
		return fmt.Errorf("failed to save recipe: %w", err)
	}
	return nil
}

// Add this new function
func (s *ProductService) DeleteProduct(id int) error {
    // We use Soft Delete (is_active = 0) so we don't break old sales records
    _, err := s.db.Exec("UPDATE products SET is_active = 0 WHERE id = ?", id)
    return err
}

// 4. GET RECIPE (To view ingredients)
func (s *ProductService) GetRecipe(productID int) ([]domain.RecipeItem, error) {
	query := `
		SELECT r.product_id, r.material_id, m.name, r.qty_needed 
		FROM recipes r
		JOIN raw_materials m ON r.material_id = m.id
		WHERE r.product_id = ?
	`
	rows, err := s.db.Query(query, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.RecipeItem
	for rows.Next() {
		var i domain.RecipeItem
		if err := rows.Scan(&i.ProductID, &i.RawMaterialID, &i.MaterialName, &i.QtyNeeded); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, nil
}