package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/omartamer002/Warehouse-Management-System/database"
	"github.com/omartamer002/Warehouse-Management-System/models"
)

func CreateStock(c *gin.Context) {
	var stock models.Stock
	if err := c.ShouldBindJSON(&stock); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `INSERT INTO stocks (name, quantity, price) VALUES (?, ?, ?)`
	result, err := database.DB.Exec(query, stock.Name, stock.Quantity, stock.Price)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create stock"})
		return
	}

	id, _ := result.LastInsertId()
	stock.ID = int(id)
	c.JSON(http.StatusCreated, stock)
}

func GetStocks(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, name, quantity, price FROM stocks")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stocks"})
		return
	}
	defer rows.Close()

	var stocks []models.Stock
	for rows.Next() {
		var stock models.Stock
		if err := rows.Scan(&stock.ID, &stock.Name, &stock.Quantity, &stock.Price); err != nil {
			continue
		}
		stocks = append(stocks, stock)
	}
	c.JSON(http.StatusOK, stocks)
}

func UpdateStock(c *gin.Context) {
	id := c.Param("id")
	var stock models.Stock
	if err := c.ShouldBindJSON(&stock); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `UPDATE stocks SET name=?, quantity=?, price=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := database.DB.Exec(query, stock.Name, stock.Quantity, stock.Price, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update stock"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Stock updated successfully"})
}

func DeleteStock(c *gin.Context) {
	id := c.Param("id")
	_, err := database.DB.Exec("DELETE FROM stocks WHERE id=?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete stock"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Stock deleted successfully"})
}
