const mongoose = require("mongoose");

const ProductSchema = new mongoose.Schema(
  {
    sellerId: {
      type: String,
      required: true
    },
    namaProduk: {
      type: String,
      required: true
    },
    harga: {
      type: Number,
      required: true
    },
    lamaPakai: {
      type: String
    },
    gambar: {
      type: [String] // array URL gambar
    },
    deskripsi: {
      type: String
    }
  },
  { timestamps: true }
);

module.exports = mongoose.model("Product", ProductSchema);
