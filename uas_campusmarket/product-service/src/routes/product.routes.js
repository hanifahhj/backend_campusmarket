const express = require("express");
const router = express.Router();
const multer = require("multer");
const path = require("path");
const fs = require("fs"); // <--- PENTING: Import FS ditambahkan

// Import Controller yang sudah ada
const controller = require("../controllers/product.controller");

// ==========================================
// 1. KONFIGURASI MULTER (UPLOAD GAMBAR)
// ==========================================

// Menentukan lokasi penyimpanan dan nama file
const storage = multer.diskStorage({
  destination: function (req, file, cb) {
    // FIX: Gunakan path absolute agar Node.js tidak bingung
    // __dirname = folder saat ini (src/routes)
    // ../../uploads = mundur 2 folder ke root project lalu masuk uploads
    const uploadPath = path.join(__dirname, '../../uploads');

    // FIX: Cek apakah folder ada? Jika tidak, buat otomatis.
    if (!fs.existsSync(uploadPath)) {
      fs.mkdirSync(uploadPath, { recursive: true });
    }

    cb(null, uploadPath);
  },
  filename: function (req, file, cb) {
    // Format nama file: TIMESTAMP-NAMAFILENYA.jpg
    cb(null, Date.now() + "-" + file.originalname);
  },
});

// ============================================================
// FILTER: DEBUGGING & BYPASS
// ============================================================
const fileFilter = (req, file, cb) => {
  // Log untuk debugging
  console.log("-----------------------------------------");
  console.log(">>> Menerima File: ", file.originalname);
  console.log(">>> Tipe Mime: ", file.mimetype);
  console.log("-----------------------------------------");

  // Terima semua file sementara waktu
  cb(null, true); 
};

const upload = multer({ 
  storage: storage,
  limits: {
    fileSize: 1024 * 1024 * 5 // Batas ukuran file 5MB
  },
  fileFilter: fileFilter
});

// ==========================================
// 2. ROUTE KHUSUS UPLOAD
// ==========================================

router.post("/upload", upload.single("image"), (req, res) => {
  try {
    if (!req.file) {
      return res.status(400).json({ message: "Tidak ada file yang diupload" });
    }

    // Konstruksi URL Gambar agar bisa diakses browser/flutter
    // Hasil: http://localhost:8092/uploads/123456-gambar.jpg
    const imageUrl = `${req.protocol}://${req.get("host")}/uploads/${req.file.filename}`;

    res.status(200).json({ 
      message: "Upload berhasil",
      url: imageUrl 
    });
  } catch (err) {
    console.error("Error Upload:", err);
    res.status(500).json({ message: err.message });
  }
});

// ==========================================
// 3. ROUTE CRUD PRODUCT
// ==========================================

router.post("/", controller.createProduct);       // Create
router.get("/", controller.getAllProducts);       // Read All
router.get("/:id", controller.getProductById);    // Read One
router.put("/:id", controller.updateProduct);     // Update
router.delete("/:id", controller.deleteProduct);  // Delete

// ==========================================
// 4. ROUTE REVIEWS
// ==========================================

router.post("/:id/reviews", controller.addReview);
router.get("/:id/reviews", controller.getProductReviews);

module.exports = router;