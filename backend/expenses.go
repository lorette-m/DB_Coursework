package backend

import (
	"context"
	"fmt"
)

type ExpensesService struct{}

func (e *ExpensesService) GetExpenses() ([]Expense, error) {
	rows, err := DB.Query(context.Background(),
		"SELECT id, expense_item_id, amount, charge_date FROM charges ORDER BY id",
	)
	if err != nil {
		fmt.Println("GetExpenses query error:", err)
		return nil, err
	}
	defer rows.Close()

	var res []Expense
	for rows.Next() {
		var it Expense
		if err := rows.Scan(&it.ID, &it.ExpenseItemID, &it.Amount, &it.ChargeDate); err != nil {
			fmt.Println("GetExpenses scan error:", err)
			return nil, err
		}
		res = append(res, it)
	}
	return res, nil
}

func (e *ExpensesService) AddExpense(expenseItemID int, amount float64) error {
	_, err := DB.Exec(context.Background(),
		"INSERT INTO charges (expense_item_id, amount, charge_date) VALUES ($1,$2, CURRENT_DATE)",
		expenseItemID, amount,
	)
	if err != nil {
		fmt.Println("AddExpense error:", err)
	}
	return err
}

// DeleteExpense удаляет запись о расходе по ID
func (e *ExpensesService) DeleteExpense(expenseID int) error {
	_, err := DB.Exec(context.Background(),
		"DELETE FROM charges WHERE id=$1",
		expenseID,
	)
	if err != nil {
		fmt.Println("DeleteExpense error:", err)
	}
	return err
}

// UpdateExpense изменяет существующую запись о расходе
func (e *ExpensesService) UpdateExpense(expenseID int, expenseItemID int, amount float64) error {
	_, err := DB.Exec(context.Background(),
		"UPDATE charges SET expense_item_id=$1, amount=$2 WHERE id=$3",
		expenseItemID, amount, expenseID,
	)
	if err != nil {
		fmt.Println("UpdateExpense error:", err)
	}
	return err
}
