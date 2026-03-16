package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/omartamer002/Warehouse-Management-System/database"
	"github.com/omartamer002/Warehouse-Management-System/models"
)

func CreateOrder(c *gin.Context) {
	var order models.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Start transaction to ensure atomicity
	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start transaction"})
		return
	}

	// Check stock
	var currentQty int
	err = tx.QueryRow("SELECT quantity FROM stocks WHERE id = ?", order.StockID).Scan(&currentQty)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Stock item not found"})
		return
	}

	if currentQty < order.Quantity {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient stock"})
		return
	}

	// Decrement stock
	_, err = tx.Exec("UPDATE stocks SET quantity = quantity - ? WHERE id = ?", order.Quantity, order.StockID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update stock"})
		return
	}

	// Create order
	query := `INSERT INTO orders (user_id, stock_id, quantity, status) VALUES (?, ?, ?, ?)`
	result, err := tx.Exec(query, order.UserID, order.StockID, order.Quantity, "Pending")
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction"})
		return
	}

	id, _ := result.LastInsertId()
	order.ID = int(id)
	order.Status = "Pending"
	c.JSON(http.StatusCreated, order)
}

func GetOrders(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, user_id, stock_id, quantity, status FROM orders")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch orders"})
		return
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		if err := rows.Scan(&order.ID, &order.UserID, &order.StockID, &order.Quantity, &order.Status); err != nil {
			continue
		}
		orders = append(orders, order)
	}
	c.JSON(http.StatusOK, orders)
}
