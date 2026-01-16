package models

type OrderItem struct {
	ID         uint    `gorm:"primaryKey" json:"id"`
	OrderID    uint    `json:"order_id"`
	ProductID  string  `json:"product_id"`
	SellerID   int     `json:"seller_id"`
	NamaProduk string  `json:"nama_produk"`
	Harga      float64 `json:"harga"`
	LamaPakai  string  `json:"lama_pakai"`
	Gambar     string  `json:"gambar"`
	Deskripsi  string  `json:"deskripsi"`
}