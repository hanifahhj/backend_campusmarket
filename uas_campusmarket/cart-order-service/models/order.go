package models

import "time"

type Order struct {
    ID         uint        `json:"ID" gorm:"primaryKey"`
    BuyerID    int         `json:"buyer_id"`
    Status     string      `json:"status"`
    TotalPrice float64     `json:"total_price"`
    CreatedAt  time.Time   `json:"created_at"`
    Items      []OrderItem `json:"Items" gorm:"foreignKey:OrderID"` // INI WAJIB ADA
}