package backend

import (
	"context"
	"fmt"
)

type CategoryService struct{}

func (c *CategoryService) GetCategories() ([]ExpenseCategory, error) {
	rows, err := DB.Query(context.Background(), "SELECT id, name FROM expense_items ORDER BY id")
	if err != nil {
		fmt.Println("GetCategories query error:", err)
		return nil, err
	}
	defer rows.Close()

	var res []ExpenseCategory
	for rows.Next() {
		var it ExpenseCategory
		if err := rows.Scan(&it.ID, &it.Name); err != nil {
			fmt.Println("GetCategories scan error:", err)
			return nil, err
		}
		res = append(res, it)
	}
	return res, nil
}

func (c *CategoryService) AddCategory(name string) error {
	_, err := DB.Exec(context.Background(),
		"INSERT INTO expense_items (name) VALUES ($1)", name)
	if err != nil {
		fmt.Println("AddCategory error:", err)
	}
	return err
}

func (c *CategoryService) DeleteCategory(id int) error {
	_, err := DB.Exec(context.Background(),
		"DELETE FROM expense_items WHERE id=$1", id)
	if err != nil {
		fmt.Println("DeleteCategory error:", err)
	}
	return err
}
