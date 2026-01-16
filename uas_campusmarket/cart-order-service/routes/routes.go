package routes

import (
	"cart-order-service/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	// === ROUTES KERANJANG ===
	r.POST("/cart", controllers.AddToCart)
	r.GET("/cart/:id", controllers.GetCart)
	r.GET("/cart", controllers.GetAllCarts)
	r.PUT("/cart/:id", controllers.EditCart)
	r.DELETE("/cart/:id", controllers.RemoveFromCart)

	// === ROUTES CHECKOUT & ORDER ===
	r.POST("/checkout/:buyerId", controllers.Checkout)

	// PENTING: Gunakan GetOrdersByBuyer (yang ada preload items)
	// Hapus baris controllers.GetOrders yang lama agar tidak crash
	r.GET("/orders/:buyerId", controllers.GetOrdersByBuyer)

	r.GET("/seller-orders/:sellerId", controllers.GetOrdersBySeller) // Lihat pesanan masuk
    r.PUT("/orders/:id/status", controllers.UpdateOrderStatus)       // Update status
}