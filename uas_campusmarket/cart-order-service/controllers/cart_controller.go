package controllers

import (
	"net/http"

	"cart-order-service/config"
	"cart-order-service/models"
	"github.com/gin-gonic/gin"
)

func AddToCart(c *gin.Context) {
    var cart models.Cart

    if err := c.ShouldBindJSON(&cart); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    // sekarang cart.Gambar sudah string, simpan langsung
    if err := config.DB.Create(&cart).Error; err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(200, gin.H{"message": "Cart added successfully", "cart": cart})
}


func GetCart(c *gin.Context) {
	buyerId := c.Param("id")
	var carts []models.Cart
	config.DB.Where("buyer_id = ?", buyerId).Find(&carts)
	c.JSON(http.StatusOK, carts)
}

func EditCart(c *gin.Context) {
	id := c.Param("id") // ambil cart ID dari URL
	var cart models.Cart

	// Cek dulu cart ada atau tidak
	if err := config.DB.First(&cart, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Cart item not found"})
		return
	}

	// Bind JSON body ke struct baru (data update)
	var input models.Cart
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// Update field yang ingin diubah
	cart.NamaProduk = input.NamaProduk
	cart.Harga = input.Harga
	cart.LamaPakai = input.LamaPakai
	cart.Gambar = input.Gambar // string
	cart.Deskripsi = input.Deskripsi

	// Simpan update
	if err := config.DB.Save(&cart).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Cart updated successfully", "cart": cart})
}


func RemoveFromCart(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Cart{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Item removed"})
}
// GET /cart  → ambil semua cart
func GetAllCarts(c *gin.Context) {
	var carts []models.Cart
	config.DB.Find(&carts) // ambil semua
	c.JSON(http.StatusOK, carts)
}
