package config

import (
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "root:root@tcp(cart-order-db:3306)/cartorderdb?charset=utf8mb4&parseTime=True&loc=Local"

	var err error
	for i := 1; i <= 10; i++ {
		DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			log.Println("✅ MySQL connected")
			return
		}

		log.Printf("⏳ Waiting for MySQL... (%d/10)", i)
		time.Sleep(3 * time.Second)
	}

	log.Fatal("❌ MySQL not ready after retry")
}
