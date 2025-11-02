-- Insert categories
INSERT INTO categories (code, name) VALUES
('CLOTHING', 'Clothing'),
('SHOES', 'Shoes'),
('ACCESSORIES', 'Accessories');

-- Update products with category IDs
UPDATE products SET category_id = 1 WHERE code IN ('PROD001', 'PROD004', 'PROD007');
UPDATE products SET category_id = 2 WHERE code IN ('PROD002', 'PROD006');
UPDATE products SET category_id = 3 WHERE code IN ('PROD003', 'PROD005', 'PROD008');
