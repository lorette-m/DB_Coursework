package backend

import "context"

type ReportService struct{}

// Сумма продаж
func (r *ReportService) SalesTotal() (float64, error) {
	var total float64
	err := DB.QueryRow(context.Background(),
		"SELECT COALESCE(SUM(amount),0) FROM sales",
	).Scan(&total)
	return total, err
}

// Сумма расходов
func (r *ReportService) ExpensesTotal() (float64, error) {
	var total float64
	err := DB.QueryRow(context.Background(),
		"SELECT COALESCE(SUM(amount),0) FROM charges",
	).Scan(&total)
	return total, err
}
