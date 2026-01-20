package service

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/jung-kurt/gofpdf"
)

type ReportService struct {
	db *sql.DB
}

func NewReportService(db *sql.DB) *ReportService {
	return &ReportService{db: db}
}

// --- 1. DATA LIFECYCLE ---
func (s *ReportService) RunNightlyCleanup() error {
	// Keep 3 months of history (Fixed from 2 months)
	_, err := s.db.Exec(`DELETE FROM transactions WHERE created_at < date('now', '-3 months')`)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`DELETE FROM stock_logs WHERE created_at < date('now', '-3 months')`)
	if err != nil {
		return err
	}
	return nil
}

// --- 2. DATA FETCHING ---

type ReportTransaction struct {
	ID          int     `json:"id"`
	Time        string  `json:"time"`
	Total       float64 `json:"total"`
	ItemsDetail string  `json:"items_detail"`
}

type ReportStockLog struct {
	ID           int     `json:"id"`
	Time         string  `json:"time"`
	MaterialName string  `json:"material_name"`
	Change       int     `json:"change"`
	Reason       string  `json:"reason"`
	SupplierName string  `json:"supplier_name"`
	Cost         float64 `json:"cost"`
}

func (s *ReportService) GetDailySales() ([]ReportTransaction, error) {
	startOfDay := time.Now().Format("2006-01-02") + " 00:00:00"
	return s.fetchTransactions(startOfDay)
}

func (s *ReportService) GetMonthlySales() ([]ReportTransaction, error) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02 15:04:05")
	return s.fetchTransactions(startOfMonth)
}

func (s *ReportService) fetchTransactions(dateFilter string) ([]ReportTransaction, error) {
	query := `
		SELECT 
			t.id, 
			t.created_at, 
			t.total_amount_cents, 
			(
				SELECT GROUP_CONCAT(product_name_snapshot || ' (x' || quantity || ')', ', ')
				FROM transaction_items 
				WHERE transaction_id = t.id
			) as details
		FROM transactions t
		WHERE t.created_at >= ?
		ORDER BY t.created_at DESC`

	rows, err := s.db.Query(query, dateFilter)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ReportTransaction
	for rows.Next() {
		var t ReportTransaction
		var cents int
		var details sql.NullString
		rows.Scan(&t.ID, &t.Time, &cents, &details)
		t.Total = float64(cents) / 100.0
		t.ItemsDetail = details.String
		list = append(list, t)
	}
	return list, nil
}

func (s *ReportService) GetStockInRecords() ([]ReportStockLog, error) {
	query := `
		SELECT 
			sl.id, 
			sl.created_at, 
			rm.name, 
			sl.change_amount, 
			sl.reason_code,
			COALESCE(sup.name, 'Unknown'),
			COALESCE(sl.cost_cents, 0)
		FROM stock_logs sl
		JOIN raw_materials rm ON sl.material_id = rm.id
		LEFT JOIN suppliers sup ON sl.supplier_id = sup.id
		WHERE sl.change_amount > 0
		ORDER BY sl.created_at DESC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ReportStockLog
	for rows.Next() {
		var l ReportStockLog
		var costCents int
		rows.Scan(&l.ID, &l.Time, &l.MaterialName, &l.Change, &l.Reason, &l.SupplierName, &costCents)
		l.Cost = float64(costCents) / 100.0
		list = append(list, l)
	}
	return list, nil
}

// --- 3. PDF GENERATION (UPDATED FOR SAVE DIALOG) ---

func (s *ReportService) GenerateDailyPDF(destPath string) error {
	data, err := s.GetDailySales()
	if err != nil { return err }
	return s.generateSalesPDF(data, "Daily_Sales", destPath)
}

func (s *ReportService) GenerateMonthlyPDF(destPath string) error {
	data, err := s.GetMonthlySales()
	if err != nil { return err }
	return s.generateSalesPDF(data, "Monthly_Sales", destPath)
}

func (s *ReportService) generateSalesPDF(data []ReportTransaction, title string, destPath string) error {
	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, title+" Report")
	pdf.Ln(12)

	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(20, 10, "ID")
	pdf.Cell(50, 10, "Time")
	pdf.Cell(170, 10, "Items Sold")
	pdf.Cell(30, 10, "Total (LKR)")
	pdf.Ln(10)

	pdf.SetFont("Arial", "", 9)
	var grandTotal float64

	for _, row := range data {
		pdf.Cell(20, 10, strconv.Itoa(row.ID))
		pdf.Cell(50, 10, row.Time)
		pdf.Cell(170, 10, row.ItemsDetail)
		pdf.Cell(30, 10, fmt.Sprintf("%.2f", row.Total))
		pdf.Ln(10)
		grandTotal += row.Total
	}

	pdf.Ln(5)
	pdf.SetFont("Arial", "B", 12)
	pdf.Cell(240, 10, "Grand Total:")
	pdf.Cell(30, 10, fmt.Sprintf("%.2f", grandTotal))

	return pdf.OutputFileAndClose(destPath)
}

func (s *ReportService) GenerateStockInPDF(destPath string) error {
	data, err := s.GetStockInRecords()
	if err != nil { return err }

	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "Stock In Records")
	pdf.Ln(12)

	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(40, 10, "Time")
	pdf.Cell(40, 10, "Material")
	pdf.Cell(50, 10, "Supplier")
	pdf.Cell(20, 10, "Qty")
	pdf.Cell(30, 10, "Cost (LKR)")
	pdf.Ln(10)

	pdf.SetFont("Arial", "", 10)
	for _, row := range data {
		pdf.Cell(40, 10, row.Time)
		pdf.Cell(40, 10, row.MaterialName)
		pdf.Cell(50, 10, row.SupplierName)
		pdf.Cell(20, 10, strconv.Itoa(row.Change))
		pdf.Cell(30, 10, fmt.Sprintf("%.2f", row.Cost))
		pdf.Ln(10)
	}

	return pdf.OutputFileAndClose(destPath)
}