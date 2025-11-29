package backend

import "time"

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type StorageItem struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Qty    int     `json:"qty"`
	Amount float64 `json:"amount"` // соответствует amount в warehouses
}

type ExpenseCategory struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Sale struct {
	ID       int       `json:"id"`
	ItemID   int       `json:"item_id"`
	Quantity int       `json:"quantity"`
	Amount   float64   `json:"amount"`
	SaleDate time.Time `json:"sale_date"`
}

type Expense struct {
	ID            int       `json:"id"`
	ExpenseItemID int       `json:"expense_item_id"`
	Amount        float64   `json:"amount"`
	ChargeDate    time.Time `json:"charge_date"`
}
