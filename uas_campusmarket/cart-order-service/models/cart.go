package models

type Cart struct {
	ID         uint    `gorm:"primaryKey" json:"id"`
	BuyerID    int     `json:"buyer_id"`
	ProductID  string  `json:"product_id"`  // Perhatikan P, I, D besar semua
	SellerID   int     `json:"seller_id"`   // Perhatikan S, I, D besar semua
	NamaProduk string  `json:"nama_produk"` // N dan P besar
	Harga      float64 `json:"harga"`       // H besar
	LamaPakai  string  `json:"lama_pakai"`  // L dan P besar
	Gambar     string  `json:"gambar"`      // G besar
	Deskripsi  string  `json:"deskripsi"`   // D besar
}