package controllers

import (
	"cart-order-service/config"
	"cart-order-service/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Checkout(c *gin.Context) {
	var items []models.Cart
	buyerId := c.Param("buyerId")

	// Ambil barang di keranjang
	config.DB.Where("buyer_id = ?", buyerId).Find(&items)

	// [PERBAIKAN KEAMANAN] Cek apakah keranjang kosong
	if len(items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Keranjang kosong, tidak bisa checkout"})
		return
	}

	// Buat Order Baru
	order := models.Order{
		BuyerID:   items[0].BuyerID,
		Status:    "PENDING",
		CreatedAt: time.Now(),
		TotalPrice: 0, // Nanti dihitung di loop
	}

	config.DB.Create(&order)

	var totalHarga float64 = 0

	// Pindahkan item dari Cart ke OrderItem
	for _, item := range items {
		orderItem := models.OrderItem{
			OrderID:    order.ID,
			ProductID:  item.ProductID,
			SellerID:   item.SellerID,
			NamaProduk: item.NamaProduk,
			Harga:      item.Harga,
			LamaPakai:  item.LamaPakai,
			Gambar:     item.Gambar,
			Deskripsi:  item.Deskripsi,
		}
		config.DB.Create(&orderItem)
		totalHarga += item.Harga
	}

	// Update Total Harga di Order (Opsional tapi bagus)
	config.DB.Model(&order).Update("total_price", totalHarga)

	// Kosongkan Keranjang
	config.DB.Where("buyer_id = ?", buyerId).Delete(&models.Cart{})

	c.JSON(http.StatusOK, gin.H{
		"message":  "Checkout berhasil",
		"order_id": order.ID,
	})
}

// GetOrders (Versi Lama - Tanpa Detail Barang)
func GetOrders(c *gin.Context) {
	buyerId := c.Param("buyerId")
	var orders []models.Order
	config.DB.Where("buyer_id = ?", buyerId).Find(&orders)
	c.JSON(http.StatusOK, orders)
}

// GetOrdersByBuyer (Versi BARU - DENGAN Detail Barang/Preload)
// Ini yang akan kita pakai di Flutter nanti
func GetOrdersByBuyer(c *gin.Context) {
	buyerID := c.Param("buyerId")

	var orders []models.Order
	
	// Preload("Items") sangat penting! 
	// Ini menyuruh GORM mengambil data di tabel order_items juga.
	if err := config.DB.Preload("Items").Where("buyer_id = ?", buyerID).Order("created_at desc").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"orders": orders})
}

// GetOrdersBySeller mengambil order yang memiliki item dari seller tertentu
func GetOrdersBySeller(c *gin.Context) {
	sellerID := c.Param("sellerId")

	var orders []models.Order
	
	// Query Canggih: Cari Order dimana ID-nya ada di dalam daftar OrderItems milik Seller ini
	// Subquery: SELECT order_id FROM order_items WHERE seller_id = ?
	subQuery := config.DB.Table("order_items").Select("order_id").Where("seller_id = ?", sellerID)

	// Main Query: SELECT * FROM orders WHERE id IN (subQuery)
	if err := config.DB.Preload("Items").Where("id IN (?)", subQuery).Order("created_at desc").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"orders": orders})
}

// UpdateOrderStatus mengubah status pesanan (misal: PENDING -> DIKIRIM)
func UpdateOrderStatus(c *gin.Context) {
	orderID := c.Param("id")
	
	var input struct {
		Status string `json:"status"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update status di database
	if err := config.DB.Model(&models.Order{}).Where("id = ?", orderID).Update("status", input.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Status berhasil diupdate"})
}