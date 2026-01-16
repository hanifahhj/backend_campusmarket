package main

import (
	"cart-order-service/config"
	"cart-order-service/models"
	"cart-order-service/routes"

	"github.com/gin-contrib/cors" // 1. IMPORT BARU (Wajib)
	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	config.DB.AutoMigrate(
		&models.Cart{},
		&models.Order{},
		&models.OrderItem{},
	)

	r := gin.Default()

	// 2. KONFIGURASI CORS (TAMBAHKAN BAGIAN INI)
	// Ini memberitahu browser bahwa "Flutter Web boleh mengakses backend ini"
	configCors := cors.Config{
		AllowOrigins:     []string{"*"}, // Bolehkan semua asal (localhost flutter, hp, dll)
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}
	r.Use(cors.New(configCors))
	// -----------------------------------------

	routes.RegisterRoutes(r)

	r.Run(":3000")
}