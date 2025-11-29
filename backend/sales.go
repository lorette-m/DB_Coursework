package backend

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type SalesService struct{}

// ... (GetSales остается без изменений) ...

func (s *SalesService) GetSales() ([]Sale, error) {
	rows, err := DB.Query(context.Background(),
		"SELECT id, warehouse_id, quantity, amount, sale_date FROM sales ORDER BY id",
	)
	if err != nil {
		fmt.Println("GetSales query error:", err)
		return nil, err
	}
	defer rows.Close()

	var res []Sale
	for rows.Next() {
		var it Sale
		if err := rows.Scan(&it.ID, &it.ItemID, &it.Quantity, &it.Amount, &it.SaleDate); err != nil {
			fmt.Println("GetSales scan error:", err)
			return nil, err
		}
		res = append(res, it)
	}
	return res, nil
}

// AddSale проверяет остаток и в транзакции добавляет запись и уменьшает количество на складе
func (s *SalesService) AddSale(warehouseID int, qty int, amount float64) error {
	ctx := context.Background()
	tx, err := DB.Begin(ctx)
	if err != nil {
		fmt.Println("AddSale Begin error:", err)
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	// Получаем текущее количество
	var curQty int
	err = tx.QueryRow(ctx, "SELECT quantity FROM warehouses WHERE id=$1", warehouseID).Scan(&curQty)
	if err != nil {
		if err == pgx.ErrNoRows {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("warehouse %d not found", warehouseID)
		}
		_ = tx.Rollback(ctx)
		fmt.Println("AddSale select qty error:", err)
		return err
	}

	if curQty < qty {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("not enough stock: have %d, need %d", curQty, qty)
	}

	// Вставляем продажу (amount - суммарная сумма продажи)
	_, err = tx.Exec(ctx, "INSERT INTO sales (warehouse_id, quantity, amount, sale_date) VALUES ($1,$2,$3, CURRENT_DATE)", warehouseID, qty, amount)
	if err != nil {
		_ = tx.Rollback(ctx)
		fmt.Println("AddSale insert error:", err)
		return err
	}

	// Обновляем склад
	_, err = tx.Exec(ctx, "UPDATE warehouses SET quantity = quantity - $1 WHERE id=$2", qty, warehouseID)
	if err != nil {
		_ = tx.Rollback(ctx)
		fmt.Println("AddSale update qty error:", err)
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		fmt.Println("AddSale commit error:", err)
		return err
	}

	return nil
}

// DeleteSale удаляет продажу и возвращает товар на склад в рамках транзакции
func (s *SalesService) DeleteSale(saleID int) error {
	ctx := context.Background()
	tx, err := DB.Begin(ctx)
	if err != nil {
		fmt.Println("DeleteSale Begin error:", err)
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	// 1. Получаем ID товара и количество (warehouse_id, quantity) из удаляемой продажи
	var warehouseID int
	var quantity int
	err = tx.QueryRow(ctx, "SELECT warehouse_id, quantity FROM sales WHERE id=$1", saleID).Scan(&warehouseID, &quantity)
	if err != nil {
		if err == pgx.ErrNoRows {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("sale %d not found", saleID)
		}
		_ = tx.Rollback(ctx)
		fmt.Println("DeleteSale select error:", err)
		return err
	}

	// 2. Удаляем запись о продаже
	_, err = tx.Exec(ctx, "DELETE FROM sales WHERE id=$1", saleID)
	if err != nil {
		_ = tx.Rollback(ctx)
		fmt.Println("DeleteSale delete error:", err)
		return err
	}

	// 3. Возвращаем товар на склад (увеличиваем количество)
	_, err = tx.Exec(ctx, "UPDATE warehouses SET quantity = quantity + $1 WHERE id=$2", quantity, warehouseID)
	if err != nil {
		_ = tx.Rollback(ctx)
		fmt.Println("DeleteSale update qty error:", err)
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		fmt.Println("DeleteSale commit error:", err)
		return err
	}

	return nil
}

// UpdateSale изменяет существующую продажу, корректируя остатки на складе в транзакции.
func (s *SalesService) UpdateSale(saleID int, newWarehouseID int, newQty int, newAmount float64) error {
	ctx := context.Background()
	tx, err := DB.Begin(ctx)
	if err != nil {
		fmt.Println("UpdateSale Begin error:", err)
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	// 1. Получаем старые значения (ID товара и количество)
	var oldWarehouseID int
	var oldQuantity int
	err = tx.QueryRow(ctx, "SELECT warehouse_id, quantity FROM sales WHERE id=$1", saleID).Scan(&oldWarehouseID, &oldQuantity)
	if err != nil {
		if err == pgx.ErrNoRows {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("sale %d not found", saleID)
		}
		_ = tx.Rollback(ctx)
		fmt.Println("UpdateSale select old values error:", err)
		return err
	}

	// 2. Сначала возвращаем старый товар на склад (как при удалении)
	_, err = tx.Exec(ctx, "UPDATE warehouses SET quantity = quantity + $1 WHERE id=$2", oldQuantity, oldWarehouseID)
	if err != nil {
		_ = tx.Rollback(ctx)
		fmt.Println("UpdateSale return old qty error:", err)
		return err
	}

	// 3. Проверяем, достаточно ли нового товара (если ID товара изменился)
	var curQty int
	err = tx.QueryRow(ctx, "SELECT quantity FROM warehouses WHERE id=$1", newWarehouseID).Scan(&curQty)
	if err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("warehouse %d not found for new item", newWarehouseID)
	}

	if curQty < newQty {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("not enough stock for new sale: have %d, need %d", curQty, newQty)
	}

	// 4. Обновляем саму запись о продаже
	_, err = tx.Exec(ctx, "UPDATE sales SET warehouse_id=$1, quantity=$2, amount=$3 WHERE id=$4", newWarehouseID, newQty, newAmount, saleID)
	if err != nil {
		_ = tx.Rollback(ctx)
		fmt.Println("UpdateSale update sale error:", err)
		return err
	}

	// 5. Вычитаем новое количество со склада
	_, err = tx.Exec(ctx, "UPDATE warehouses SET quantity = quantity - $1 WHERE id=$2", newQty, newWarehouseID)
	if err != nil {
		_ = tx.Rollback(ctx)
		fmt.Println("UpdateSale deduct new qty error:", err)
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		fmt.Println("UpdateSale commit error:", err)
		return err
	}

	return nil
}
