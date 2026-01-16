const express = require("express");
const cors = require("cors");
// --- TAMBAHKAN BARIS INI (PENTING!) ---
const path = require("path"); 
// --------------------------------------

const productRoutes = require("./routes/product.routes");

const app = express();

app.use(cors());
app.use(express.json());

// Baris ini yang tadi error, sekarang akan berhasil karena 'path' sudah didefinisikan
app.use('/uploads', express.static(path.join(__dirname, '../uploads')));

app.use("/products", productRoutes);

module.exports = app;