package repository

import (
	"database/sql"
	"coffee-shop/domain"
	"fmt"
)

// SQLiteOrderRepo implements the OrderRepository interface using SQLite.
type SQLiteOrderRepo struct {
	db *sql.DB
}

// NewSQLiteOrderRepo creates a new SQLiteOrderRepo.
func NewSQLiteOrderRepo(db *sql.DB) *SQLiteOrderRepo {
	return &SQLiteOrderRepo{db: db}
}

// Save inserts a new order into the database.
func (r *SQLiteOrderRepo) Save(order *domain.Order) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	_, err = tx.Exec("INSERT INTO orders (id, total, created_at, status) VALUES (?, ?, ?, ?)",
		order.ID, order.Total, order.CreatedAt, order.Status)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to insert order: %w", err)
	}

	for _, item := range order.Items {
		_, err = tx.Exec("INSERT INTO order_items (order_id, coffee_id, quantity, price) VALUES (?, ?, ?, ?)",
			order.ID, item.Coffee.ID, item.Quantity, item.Coffee.Price)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to insert order item: %w", err)
		}
	}

	return tx.Commit()
}

// FindByID retrieves an order by its ID.
func (r *SQLiteOrderRepo) FindByID(id string) (*domain.Order, error) {
	row := r.db.QueryRow("SELECT id, total, created_at, status FROM orders WHERE id = ?", id)

	var order domain.Order
	if err := row.Scan(&order.ID, &order.Total, &order.CreatedAt, &order.Status); err != nil {
		return nil, fmt.Errorf("failed to find order: %w", err)
	}

	items, err := r.findOrderItems(id)
	if err != nil {
		return nil, err
	}
	order.Items = items

	return &order, nil
}

// FindAll retrieves all orders.
func (r *SQLiteOrderRepo) FindAll() ([]domain.Order, error) {
	rows, err := r.db.Query("SELECT id, total, created_at, status FROM orders")
	if err != nil {
		return nil, fmt.Errorf("failed to query orders: %w", err)
	}
	defer rows.Close()

	var orders []domain.Order
	for rows.Next() {
		var order domain.Order
		if err := rows.Scan(&order.ID, &order.Total, &order.CreatedAt, &order.Status); err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		items, err := r.findOrderItems(order.ID)
		if err != nil {
			return nil, err
		}
		order.Items = items

		orders = append(orders, order)
	}

	return orders, nil
}

// findOrderItems retrieves items for a specific order.
func (r *SQLiteOrderRepo) findOrderItems(orderID string) ([]domain.OrderItem, error) {
	rows, err := r.db.Query("SELECT coffee_id, quantity, price FROM order_items WHERE order_id = ?", orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to query order items: %w", err)
	}
	defer rows.Close()

	var items []domain.OrderItem
	for rows.Next() {
		var item domain.OrderItem
		var coffeeID string
		if err := rows.Scan(&coffeeID, &item.Quantity, &item.Coffee.Price); err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}
		item.Coffee.ID = coffeeID
		items = append(items, item)
	}

	return items, nil
}