-- Commerce Service Seed Data

-- Cities
INSERT INTO cities (id, name, state, country, is_active, created_at) VALUES
(1, 'New York', 'NY', 'US', true, NOW()),
(2, 'Los Angeles', 'CA', 'US', true, NOW()),
(3, 'Chicago', 'IL', 'US', true, NOW());

-- Delivery Zones
INSERT INTO delivery_zones (id, city_id, name, boundary, surge_multiplier, is_active, created_at) VALUES
(1, 1, 'Manhattan', '{"type": "Polygon", "coordinates": [[[-74.0, 40.7], [-73.9, 40.7], [-73.9, 40.8], [-74.0, 40.8], [-74.0, 40.7]]]}', 1.0, true, NOW()),
(2, 1, 'Brooklyn', '{"type": "Polygon", "coordinates": [[[-73.99, 40.6], [-73.9, 40.6], [-73.9, 40.7], [-73.99, 40.7], [-73.99, 40.6]]]}', 1.2, true, NOW());

-- Delivery Agents
INSERT INTO delivery_agents (id, user_id, name, phone, vehicle_type, is_online, current_lat, current_lng, is_active, created_at, updated_at) VALUES
(1, 1, 'John Rider', '+1234567101', 'bike', true, 40.7128, -74.0060, true, NOW(), NOW()),
(2, 2, 'Sarah Driver', '+1234567102', 'scooter', true, 40.7589, -73.9851, true, NOW(), NOW());

-- Orders
INSERT INTO orders (id, customer_id, restaurant_id, status, order_number, subtotal, tax, delivery_fee, discount, total, total_amount, currency, delivery_address, special_instructions, created_at, updated_at) VALUES
(1, 1, 1, 'delivered', 'ORD-001', 24.00, 2.00, 3.00, 0.00, 29.00, 29.00, 'USD', '{"street": "123 Main St", "city": "New York", "state": "NY", "zip": "10001"}', 'No onions', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days'),
(2, 2, 2, 'pending', 'ORD-002', 20.00, 1.50, 2.50, 0.00, 24.00, 24.00, 'USD', '{"street": "456 Oak Ave", "city": "New York", "state": "NY", "zip": "10002"}', 'Extra sauce', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
(3, 1, 3, 'preparing', 'ORD-003', 32.00, 3.00, 4.00, 0.00, 39.00, 39.00, 'USD', '{"street": "789 Pine St", "city": "New York", "state": "NY", "zip": "10003"}', 'Mild spice', NOW(), NOW());

-- Order Items
INSERT INTO order_items (id, order_id, menu_item_id, quantity, unit_price, total_price, customizations, created_at) VALUES
(1, 1, 1, 2, 12.00, 24.00, '{"extra_cheese": true}', NOW() - INTERVAL '2 days'),
(2, 2, 5, 2, 10.00, 20.00, '{"no_pickles": true}', NOW() - INTERVAL '1 day'),
(3, 3, 8, 2, 16.00, 32.00, '{"mild": true}', NOW());

-- Order Timeline Events
INSERT INTO order_timeline_events (id, order_id, event_type, description, metadata, status, message, delivered_at, created_at) VALUES
(1, 1, 'order_placed', 'Order placed successfully', '{}', 'completed', NULL, NULL, NOW() - INTERVAL '2 days'),
(2, 1, 'order_confirmed', 'Restaurant confirmed order', '{}', 'completed', NULL, NULL, NOW() - INTERVAL '2 days'),
(3, 1, 'order_prepared', 'Order is ready for pickup', '{}', 'completed', NULL, NULL, NOW() - INTERVAL '2 days'),
(4, 1, 'order_delivered', 'Order delivered to customer', '{}', 'completed', 'Order delivered', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days'),
(5, 2, 'order_placed', 'Order placed successfully', '{}', 'completed', NULL, NULL, NOW() - INTERVAL '1 day'),
(6, 3, 'order_placed', 'Order placed successfully', '{}', 'completed', NULL, NULL, NOW());

-- Payments
INSERT INTO payments (id, order_id, amount, method, status, transaction_id, payment_method_id, provider, gateway_ref, customer_id, idempotency_key, currency, created_at, processed_at, updated_at) VALUES
(1, 1, 2900, 'card', 'completed', 'txn_001', 'pm_001', 'razorpay', 'gr_001', 1, 'idem_001', 'USD', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days'),
(2, 2, 2400, 'card', 'pending', 'txn_002', 'pm_002', 'razorpay', 'gr_002', 2, 'idem_002', 'USD', NOW() - INTERVAL '1 day', NULL, NOW() - INTERVAL '1 day');

-- Wallets
INSERT INTO wallets (id, customer_id, balance, created_at, updated_at) VALUES
(1, 1, 100.00, NOW(), NOW()),
(2, 2, 75.00, NOW(), NOW());

-- Wallet Transactions
INSERT INTO wallet_transactions (id, wallet_id, amount, type, description, reference_id, created_at) VALUES
(1, 1, 100.00, 'topup', 'Wallet topup', 1, NOW() - INTERVAL '5 days'),
(2, 1, -29.00, 'payment', 'Order payment', 1, NOW() - INTERVAL '2 days'),
(3, 2, 75.00, 'topup', 'Wallet topup', 2, NOW() - INTERVAL '5 days');

-- Carts
INSERT INTO carts (id, customer_id, created_at, updated_at) VALUES
(1, 1, NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day');

-- Cart Items
INSERT INTO cart_items (id, cart_id, customer_id, menu_item_id, quantity, customizations, created_at) VALUES
(1, 1, 1, 1, 1, '{"extra_cheese": true}', NOW() - INTERVAL '1 day');

-- Coupons
INSERT INTO coupons (id, code, name, discount_type, discount_value, min_order_amount, max_discount, usage_limit, used_count, valid_from, valid_until, is_active, created_at) VALUES
(1, 'SAVE10', 'Save $10', 'fixed', 10.00, 50.00, NULL, 100, 0, NOW() - INTERVAL '1 day', NOW() + INTERVAL '30 days', true, NOW()),
(2, 'SAVE20', 'Save 20%', 'percentage', 20.00, 100.00, NULL, 50, 0, NOW() - INTERVAL '1 day', NOW() + INTERVAL '30 days', true, NOW());

-- Gift Cards
INSERT INTO gift_cards (id, code, amount, balance, purchaser_id, recipient_email, status, expires_at, created_at) VALUES
(1, 'GC100', 100.00, 100.00, 1, 'gift@example.com', 'active', NOW() + INTERVAL '1 year', NOW());

-- Subscription Plans
INSERT INTO subscription_plans (id, name, title, description, price, frequency, is_active, created_at) VALUES
(1, 'Weekly Meals', 'Weekly Meal Plan', 'Weekly meal delivery subscription', 49.99, 'weekly', true, NOW()),
(2, 'Monthly Snacks', 'Monthly Snack Box', 'Monthly snack delivery subscription', 29.99, 'monthly', true, NOW());

-- Subscriptions
INSERT INTO subscriptions (id, customer_id, plan_id, status, start_date, end_date, next_delivery_date, created_at) VALUES
(1, 1, 1, 'active', NOW() - INTERVAL '10 days', NULL, NOW() + INTERVAL '4 days', NOW() - INTERVAL '10 days');

-- Commission Tiers
INSERT INTO commission_tiers (id, tier_name, min_orders, max_orders, commission_rate, is_active) VALUES
(1, 'Bronze', 0, 50, 15.0, true),
(2, 'Silver', 51, 100, 12.0, true),
(3, 'Gold', 101, NULL, 10.0, true);

GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;