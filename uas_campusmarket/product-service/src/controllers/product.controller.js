const Product = require("../models/Product");
const Review = require("../models/Review");

/**
 * PENJUAL - Create product
 */
exports.createProduct = async (req, res) => {
  try {
    const product = await Product.create(req.body);
    res.status(201).json(product);
  } catch (err) {
    res.status(400).json({ message: err.message });
  }
};

/**
 * Get all products
 */
exports.getAllProducts = async (req, res) => {
  const products = await Product.find();
  res.json(products);
};

/**
 * Get product detail
 */
exports.getProductById = async (req, res) => {
  const product = await Product.findById(req.params.id);
  res.json(product);
};

/**
 * PENJUAL - Update product
 */
exports.updateProduct = async (req, res) => {
  const product = await Product.findByIdAndUpdate(
    req.params.id,
    req.body,
    { new: true }
  );
  res.json(product);
};

/**
 * PENJUAL - Delete product
 */
exports.deleteProduct = async (req, res) => {
  await Product.findByIdAndDelete(req.params.id);
  res.json({ message: "Product deleted" });
};

/**
 * PEMBELI - Add review
 */
exports.addReview = async (req, res) => {
  const review = await Review.create({
    productId: req.params.id,
    ...req.body
  });
  res.status(201).json(review);
};

/**
 * Get reviews by product
 */
exports.getProductReviews = async (req, res) => {
  const reviews = await Review.find({ productId: req.params.id });
  res.json(reviews);
};
