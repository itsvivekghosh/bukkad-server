-- Identity Service Seed Data
-- Customers
INSERT INTO customers (id, email, password_hash, full_name, phone_number, role, is_active, email_verified, referral_code, loyalty_points, wallet_balance, created_at, updated_at) VALUES
(1, 'test@example.com', '$2a$10$hashedpassword', 'Test User', '+1234567890', 'customer', true, true, 'TEST123', 100, 50.00, NOW(), NOW()),
(2, 'john@example.com', '$2a$10$hashedpassword', 'John Doe', '+1234567891', 'customer', true, true, 'JOHN456', 200, 75.00, NOW(), NOW()),
(3, 'jane@example.com', '$2a$10$hashedpassword', 'Jane Smith', '+1234567892', 'customer', true, true, 'JANE789', 50, 25.00, NOW(), NOW());

-- Users table
INSERT INTO users (id, email, password_hash, first_name, last_name, phone_number, role, is_active, email_verified, phone_verified, profile_completed, totp_enabled, created_at, updated_at) VALUES
(1, 'admin@example.com', '$2a$10$hashedpassword', 'Admin', 'User', '+1234567893', 'admin', true, true, true, true, false, NOW(), NOW()),
(2, 'customer@example.com', '$2a$10$hashedpassword', 'Regular', 'Customer', '+1234567894', 'customer', true, true, true, true, false, NOW(), NOW());

-- Admins table
INSERT INTO admins (id, email, password_hash, full_name, role, is_active, created_at, updated_at) VALUES
(1, 'admin@example.com', '$2a$10$hashedpassword', 'Admin User', 'admin', true, NOW(), NOW());

-- Tenants table
INSERT INTO tenants (id, name, domain, brand_name, currency, is_active, created_at, updated_at) VALUES
(1, 'Bhukkad Food', 'bhukkad.com', 'Bhukkad', 'USD', true, NOW(), NOW());

-- Membership plans
INSERT INTO membership_plans (id, name, description, price_per_month, free_delivery, discount_percent, is_active, tier_level, created_at, updated_at) VALUES
(1, 'Basic', 'Basic membership plan', 9.99, false, 0, true, 1, NOW(), NOW()),
(2, 'Premium', 'Premium membership plan', 19.99, true, 10, true, 2, NOW(), NOW()),
(3, 'Enterprise', 'Enterprise membership plan', 49.99, true, 20, true, 3, NOW(), NOW());

GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;