-- Catalog Service Seed Data
-- Cuisines
INSERT INTO cuisines (id, name, is_active, created_at, updated_at) VALUES
(1, 'Italian', true, NOW(), NOW()),
(2, 'Chinese', true, NOW(), NOW()),
(3, 'Indian', true, NOW(), NOW()),
(4, 'Mexican', true, NOW(), NOW()),
(5, 'American', true, NOW(), NOW());

-- Restaurants
INSERT INTO restaurants (id, name, description, cuisine_id, address, phone, image_url, opening_time, closing_time, is_active, is_open, is_pure_veg, avg_rating, total_reviews, average_delivery_time, minimum_order_amount, delivery_fee, free_delivery_available, free_delivery_above, commission_percent, latitude, longitude, delivery_radius_km, owner_id, license_number, fssai_number, busy_mode, tenant_id, created_at, updated_at) VALUES
(1, 'Pizza Palace', 'Authentic Italian pizza and pasta', 1, '123 Main Street', '+1234567001', 'https://example.com/pizza.jpg', '10:00', '23:00', true, true, false, 4.5, 150, 30, 15.00, 3.00, true, 25.00, 10.0, 40.7128, -74.0060, 5, 1, 'LIC123', 'FSSAI123', false, 1, NOW(), NOW()),
(2, 'Tasty Burger', 'Gourmet burgers and fries', 5, '456 Oak Avenue', '+1234567002', 'https://example.com/burger.jpg', '11:00', '22:00', true, true, false, 4.2, 200, 25, 12.00, 2.50, true, 20.00, 8.0, 40.7589, -73.9851, 5, 2, 'LIC456', 'FSSAI456', false, 1, NOW(), NOW()),
(3, 'Spice Garden', 'Authentic Indian curry and naan', 3, '789 Pine Street', '+1234567003', 'https://example.com/indian.jpg', '12:00', '22:30', true, true, true, 4.7, 100, 35, 18.00, 4.00, false, 30.00, 12.0, 40.7484, -73.9857, 5, 3, 'LIC789', 'FSSAI789', false, 1, NOW(), NOW()),
(4, 'Taco Fiesta', 'Authentic Mexican tacos', 4, '321 Cedar Lane', '+1234567004', 'https://example.com/mexican.jpg', '11:00', '21:00', true, false, false, 4.0, 80, 28, 14.00, 2.00, false, 18.00, 9.0, 40.7282, -73.9942, 5, 4, 'LIC101', 'FSSAI101', false, 1, NOW(), NOW()),
(5, 'Sushi Master', 'Fresh Japanese sushi', 2, '555 Maple Drive', '+1234567005', 'https://example.com/sushi.jpg', '12:00', '23:00', true, true, false, 4.8, 120, 40, 25.00, 5.00, false, 40.00, 15.0, 40.7614, -73.9776, 5, 5, 'LIC202', 'FSSAI202', false, 1, NOW(), NOW());

-- Menu Categories
INSERT INTO menu_categories (id, restaurant_id, name, description, display_order, active, created_at, updated_at) VALUES
(1, 1, 'Pizzas', 'Classic and specialty pizzas', 1, true, NOW(), NOW()),
(2, 1, 'Pastas', 'Traditional Italian pastas', 2, true, NOW(), NOW()),
(3, 1, 'Appetizers', 'Starters and small plates', 3, true, NOW(), NOW()),
(4, 2, 'Burgers', 'Gourmet burgers', 1, true, NOW(), NOW()),
(5, 2, 'Sides', 'Fries, onion rings, and more', 2, true, NOW(), NOW()),
(6, 3, 'Curries', 'Traditional Indian curries', 1, true, NOW(), NOW()),
(7, 3, 'Breads', 'Naan and other breads', 2, true, NOW(), NOW()),
(8, 4, 'Tacos', 'Soft and hard shell tacos', 1, true, NOW(), NOW()),
(9, 4, 'Burritos', 'Large burritos with fillings', 2, true, NOW(), NOW()),
(10, 5, 'Sushi Rolls', 'Fresh sushi rolls', 1, true, NOW(), NOW());

-- Menu Items
INSERT INTO menu_items (id, restaurant_id, category_id, name, description, price, category, is_available, is_veg, is_spicy, image_url, created_at, updated_at) VALUES
(1, 1, 1, 'Margherita Pizza', 'Classic mozzarella and tomato pizza', 12.00, 'Pizza', true, true, false, 'https://example.com/margherita.jpg', NOW(), NOW()),
(2, 1, 1, 'Pepperoni Pizza', 'Spicy pepperoni pizza', 14.00, 'Pizza', true, false, true, 'https://example.com/pepperoni.jpg', NOW(), NOW()),
(3, 1, 2, 'Spaghetti Carbonara', 'Creamy pasta with egg and cheese', 15.00, 'Pasta', true, true, false, 'https://example.com/carbonara.jpg', NOW(), NOW()),
(4, 1, 2, 'Penne Arrabbiata', 'Spicy tomato penne pasta', 13.00, 'Pasta', true, true, true, 'https://example.com/penne.jpg', NOW(), NOW()),
(5, 2, 4, 'Classic Cheeseburger', 'Juicy beef burger with cheese', 10.00, 'Burger', true, false, false, 'https://example.com/cheeseburger.jpg', NOW(), NOW()),
(6, 2, 4, 'BBQ Bacon Burger', 'Smoky BBQ burger with bacon', 13.00, 'Burger', true, false, false, 'https://example.com/bbqburger.jpg', NOW(), NOW()),
(7, 2, 5, 'French Fries', 'Crispy golden fries', 4.00, 'Side', true, true, false, 'https://example.com/fries.jpg', NOW(), NOW()),
(8, 3, 6, 'Chicken Tikka Masala', 'Tender chicken in creamy curry', 16.00, 'Curry', false, false, true, 'https://example.com/tikka.jpg', NOW(), NOW()),
(9, 3, 6, 'Paneer Butter Masala', 'Cottage cheese in rich gravy', 14.00, 'Curry', true, true, false, 'https://example.com/paneer.jpg', NOW(), NOW()),
(10, 3, 7, 'Garlic Naan', 'Freshly baked garlic bread', 3.00, 'Bread', true, true, false, 'https://example.com/naan.jpg', NOW(), NOW()),
(11, 4, 8, 'Beef Taco', 'Seasoned beef in soft tortilla', 4.50, 'Taco', true, false, true, 'https://example.com/beeftaco.jpg', NOW(), NOW()),
(12, 4, 9, 'Chicken Burrito', 'Large burrito with chicken', 11.00, 'Burrito', true, false, false, 'https://example.com/chickenburrito.jpg', NOW(), NOW()),
(13, 5, 10, 'Salmon Roll', 'Fresh salmon sushi roll', 14.00, 'Sushi Roll', false, false, false, 'https://example.com/salmonroll.jpg', NOW(), NOW()),
(14, 5, 10, 'Tuna Roll', 'Premium tuna sushi roll', 13.00, 'Sushi Roll', false, false, false, 'https://example.com/tunaroll.jpg', NOW(), NOW());

-- Reviews
INSERT INTO reviews (id, restaurant_id, menu_item_id, customer_id, rating, comment, status, created_at, updated_at) VALUES
(1, 1, 1, '1', 5, 'Best pizza in town!', 'approved', NOW(), NOW()),
(2, 1, 2, '2', 4, 'Great pepperoni pizza', 'approved', NOW(), NOW()),
(3, 2, 5, '3', 4, 'Tasty cheeseburger', 'approved', NOW(), NOW()),
(4, 3, 8, '1', 5, 'Authentic Indian flavors', 'approved', NOW(), NOW());

-- Promo Banners
INSERT INTO promo_banners (id, title, name, image_url, target_url, start_date, end_date, is_active, campaign_id, display_order, created_at) VALUES
(1, 'Summer Special', 'Summer 2024', 'https://example.com/summer.jpg', '/promo/summer', NOW(), NOW() + INTERVAL '30 days', true, 1, 1, NOW()),
(2, 'Weekend Deal', 'Weekend Promo', 'https://example.com/weekend.jpg', '/promo/weekend', NOW(), NOW() + INTERVAL '7 days', true, 2, 2, NOW());

-- Promotion Campaigns
INSERT INTO promotion_campaigns (id, name, description, discount_type, discount_value, max_discount_amount, min_order_amount, flat_discount_amount, start_date, end_date, is_active, budget, used_budget, created_at) VALUES
(1, 'Summer 20%', '20% off all orders', 'percentage', 20.00, 30.00, 30.00, 0.00, NOW(), NOW() + INTERVAL '30 days', true, 5000.00, 1000.00, NOW()),
(2, 'Flat $10', '$10 off orders over $50', 'fixed', 10.00, NULL, 50.00, 10.00, NOW(), NOW() + INTERVAL '14 days', true, 3000.00, 500.00, NOW());

GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;