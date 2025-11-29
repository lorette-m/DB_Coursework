package backend

import (
	"context"
	"fmt"
)

type StorageService struct{}

// GetItems возвращает все записи из warehouses
func (s *StorageService) GetItems() ([]StorageItem, error) {
	rows, err := DB.Query(context.Background(),
		"SELECT id, name, quantity, amount FROM warehouses ORDER BY id",
	)
	if err != nil {
		fmt.Println("GetItems query error:", err)
		return nil, err
	}
	defer rows.Close()

	var res []StorageItem
	for rows.Next() {
		var it StorageItem
		if err := rows.Scan(&it.ID, &it.Name, &it.Qty, &it.Amount); err != nil {
			fmt.Println("GetItems scan error:", err)
			return nil, err
		}
		res = append(res, it)
	}
	return res, nil
}

func (s *StorageService) AddItem(name string, qty int, amount float64) error {
	_, err := DB.Exec(context.Background(),
		"INSERT INTO warehouses (name, quantity, amount) VALUES ($1, $2, $3)",
		name, qty, amount,
	)
	if err != nil {
		fmt.Println("AddItem error:", err)
	}
	return err
}

func (s *StorageService) UpdateItem(id int, qty int, amount float64) error {
	_, err := DB.Exec(context.Background(),
		"UPDATE warehouses SET quantity=$1, amount=$2 WHERE id=$3",
		qty, amount, id,
	)
	if err != nil {
		fmt.Println("UpdateItem error:", err)
	}
	return err
}

func (s *StorageService) DeleteItem(id int) error {
	_, err := DB.Exec(context.Background(),
		"DELETE FROM warehouses WHERE id=$1",
		id,
	)
	if err != nil {
		fmt.Println("DeleteItem error:", err)
	}
	return err
}
