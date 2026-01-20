package main

import (
	"context"
	"fmt"
	"froztella/internal/database"
	"froztella/internal/domain"
	"froztella/internal/service"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime" // <--- CRITICAL IMPORT
)

type App struct {
	ctx          context.Context
	db           *database.DB
	inventorySvc *service.InventoryService
	productSvc   *service.ProductService
	posSvc       *service.POSService
	reportSvc    *service.ReportService
}

func NewApp(db *database.DB) *App {
	return &App{
		db:           db,
		inventorySvc: service.NewInventoryService(db.Conn),
		productSvc:   service.NewProductService(db.Conn),
		posSvc:       service.NewPOSService(db.Conn),
		reportSvc:    service.NewReportService(db.Conn),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Auto-Cleanup on startup
	go func() {
		fmt.Println("Running nightly data cleanup...")
		if err := a.reportSvc.RunNightlyCleanup(); err != nil {
			fmt.Println("Error during cleanup:", err)
		} else {
			fmt.Println("Cleanup complete.")
		}
	}()
}

// --- HELPER: OPEN SAVE DIALOG ---
func (a *App) promptSavePath(defaultName string) (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: defaultName,
		Title:           "Save Report PDF",
		Filters: []runtime.FileFilter{
			{DisplayName: "PDF Files (*.pdf)", Pattern: "*.pdf"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", fmt.Errorf("save cancelled")
	}
	return path, nil
}

// --- REPORTS (UPDATED) ---

func (a *App) GenerateDailyPDF() (string, error) {
	fileName := fmt.Sprintf("Daily_Sales_%s.pdf", time.Now().Format("2006-01-02"))
	path, err := a.promptSavePath(fileName)
	if err != nil {
		return "", err
	}

	err = a.reportSvc.GenerateDailyPDF(path)
	if err != nil {
		return "", err
	}
	return "Saved successfully to: " + path, nil
}

func (a *App) GenerateMonthlyPDF() (string, error) {
	fileName := fmt.Sprintf("Monthly_Sales_%s.pdf", time.Now().Format("2006-01"))
	path, err := a.promptSavePath(fileName)
	if err != nil {
		return "", err
	}

	err = a.reportSvc.GenerateMonthlyPDF(path)
	if err != nil {
		return "", err
	}
	return "Saved successfully to: " + path, nil
}

func (a *App) GenerateStockInPDF() (string, error) {
	fileName := fmt.Sprintf("Stock_Log_%s.pdf", time.Now().Format("2006-01-02"))
	path, err := a.promptSavePath(fileName)
	if err != nil {
		return "", err
	}

	err = a.reportSvc.GenerateStockInPDF(path)
	if err != nil {
		return "", err
	}
	return "Saved successfully to: " + path, nil
}

// --- REPORT DATA FETCHERS ---
func (a *App) GetDailySales() ([]service.ReportTransaction, error) {
	return a.reportSvc.GetDailySales()
}
func (a *App) GetMonthlySales() ([]service.ReportTransaction, error) {
	return a.reportSvc.GetMonthlySales()
}
func (a *App) GetStockInRecords() ([]service.ReportStockLog, error) {
	return a.reportSvc.GetStockInRecords()
}

// --- INVENTORY ---
func (a *App) AddSupplier(name, contact string) (int64, error) {
	return a.inventorySvc.AddSupplier(name, contact)
}
func (a *App) UpdateSupplier(id int, name, contact string) error {
	return a.inventorySvc.UpdateSupplier(id, name, contact)
}
func (a *App) GetSuppliers() ([]domain.Supplier, error) {
	return a.inventorySvc.GetSuppliers()
}
func (a *App) AddRawMaterial(supplierID int, name, unit string, reorderLevel int) (int64, error) {
	return a.inventorySvc.AddRawMaterial(supplierID, name, unit, reorderLevel)
}
func (a *App) GetRawMaterials() ([]domain.RawMaterial, error) {
	return a.inventorySvc.GetRawMaterials()
}
func (a *App) ReceiveStockV2(materialID, qty, supplierID, costCents int) error {
	return a.inventorySvc.ReceiveStock(materialID, qty, supplierID, costCents)
}
func (a *App) ReceiveStock(materialID, qty int) error {
	return a.inventorySvc.ReceiveStock(materialID, qty, 0, 0)
}

// --- PRODUCTS ---
func (a *App) AddProduct(name, category string, priceCents int) (int64, error) {
	return a.productSvc.AddProduct(name, category, priceCents)
}
func (a *App) GetProducts() ([]domain.Product, error) {
	return a.productSvc.GetProducts()
}
func (a *App) DeleteProduct(id int) error {
	return a.productSvc.DeleteProduct(id)
}
func (a *App) SaveRecipeItem(productID, materialID, qty int) error {
	return a.productSvc.SaveRecipeItem(productID, materialID, qty)
}
func (a *App) GetRecipe(productID int) ([]domain.RecipeItem, error) {
	return a.productSvc.GetRecipe(productID)
}

// --- POS ---
func (a *App) Checkout(items []service.CheckoutItem, totalCents int) error {
	return a.posSvc.ProcessSale(items, totalCents)
}