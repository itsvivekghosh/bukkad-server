-- Admin Service Seed Data

-- Analytics Exports
INSERT INTO analytics_exports (id, export_type, status, file_path, requested_by, created_at, completed_at) VALUES
(1, 'orders', 'completed', '/exports/orders_2024.csv', 1, NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
(2, 'restaurants', 'completed', '/exports/restaurants_2024.csv', 1, NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days'),
(3, 'riders', 'pending', NULL, 2, NOW(), NULL),
(4, 'payments', 'pending', NULL, 1, NOW(), NULL);

-- Churn Scores
INSERT INTO churn_scores (id, customer_id, risk_score, risk_level, days_since_last_order, order_count, last_order_date, calculated_at) VALUES
(1, 100, 0.85, 'HIGH', 45, 2, NOW() - INTERVAL '45 days', NOW() - INTERVAL '1 hour'),
(2, 101, 0.72, 'HIGH', 38, 3, NOW() - INTERVAL '38 days', NOW() - INTERVAL '1 hour'),
(3, 102, 0.30, 'LOW', 5, 15, NOW() - INTERVAL '5 days', NOW() - INTERVAL '1 hour'),
(4, 103, 0.55, 'MEDIUM', 20, 8, NOW() - INTERVAL '20 days', NOW() - INTERVAL '1 hour');

-- Consent Records
INSERT INTO consent_records_admin (id, customer_id, purpose, granted, granted_at, withdrawn_at, created_at) VALUES
(1, 1, 'marketing', true, NOW() - INTERVAL '30 days', NULL, NOW() - INTERVAL '30 days'),
(2, 1, 'analytics', true, NOW() - INTERVAL '30 days', NOW() - INTERVAL '5 days', NOW() - INTERVAL '5 days'),
(3, 2, 'marketing', true, NOW() - INTERVAL '20 days', NULL, NOW() - INTERVAL '20 days'),
(4, 2, 'analytics', false, NULL, NULL, NOW() - INTERVAL '20 days'),
(5, 3, 'marketing', false, NULL, NULL, NOW() - INTERVAL '10 days'),
(6, 3, 'analytics', true, NOW() - INTERVAL '10 days', NULL, NOW() - INTERVAL '10 days');

-- Data Export Requests
INSERT INTO data_export_requests (id, customer_id, status, file_path, requested_at, completed_at) VALUES
(1, 1, 'completed', '/exports/user1_data.zip', NOW() - INTERVAL '3 days', NOW() - INTERVAL '3 days'),
(2, 2, 'pending', NULL, NOW() - INTERVAL '1 day', NULL),
(3, 3, 'pending', NULL, NOW(), NULL);

-- Experiment Exposures
INSERT INTO experiment_exposures (id, experiment_key, user_id, variant, exposed_at) VALUES
(1, 'checkout_redesign', 1, 'A', NOW() - INTERVAL '7 days'),
(2, 'checkout_redesign', 2, 'B', NOW() - INTERVAL '7 days'),
(3, 'checkout_redesign', 3, 'A', NOW() - INTERVAL '7 days'),
(4, 'new_loyalty', 1, 'control', NOW() - INTERVAL '5 days'),
(5, 'new_loyalty', 2, 'treatment', NOW() - INTERVAL '5 days');

-- Feature Flags
INSERT INTO feature_flags (id, key, name, description, enabled, rollout_percentage, targeting_rules, created_at, updated_at) VALUES
(1, 'dark_mode', 'Dark Mode', 'Enable dark mode UI', true, 100, '{"all_users": true}', NOW() - INTERVAL '30 days', NOW() - INTERVAL '30 days'),
(2, 'new_checkout', 'New Checkout Flow', 'Enable new checkout experience', true, 50, '{"user_segment": "beta"}', NOW() - INTERVAL '14 days', NOW() - INTERVAL '14 days'),
(3, 'recommendations', 'Product Recommendations', 'Show product recommendations', true, 100, '{}', NOW() - INTERVAL '21 days', NOW() - INTERVAL '21 days'),
(4, 'express_delivery', 'Express Delivery', 'Enable express delivery option', false, 0, '{}', NOW() - INTERVAL '7 days', NOW() - INTERVAL '7 days');

-- Fraud Events Admin
INSERT INTO fraud_events_admin (id, user_id, event_type, risk_score, action_taken, created_at) VALUES
(1, 100, 'suspicious_login', 85, 'blocked', NOW() - INTERVAL '2 days'),
(2, 101, 'large_order', 65, 'reviewed', NOW() - INTERVAL '1 day'),
(3, 102, 'multiple_refunds', 90, 'blocked', NOW() - INTERVAL '6 hours'),
(4, 103, 'account_takeover', 70, 'investigating', NOW() - INTERVAL '2 hours');

-- Fraud Review Actions
INSERT INTO fraud_review_actions (id, fraud_event_id, reviewer_id, action, notes, created_at) VALUES
(1, 1, 1, 'block_account', 'Confirmed suspicious activity', NOW() - INTERVAL '2 days'),
(2, 2, 2, 'manual_review', 'Verified legitimate customer', NOW() - INTERVAL '1 day'),
(3, 3, 1, 'block_account', 'Multiple rapid refunds detected', NOW() - INTERVAL '6 hours');

-- Restaurant Order Stats
INSERT INTO restaurant_order_stats (id, restaurant_id, total_orders, total_revenue, avg_order_value, avg_rating, period_start, period_end, calculated_at) VALUES
(1, 1, 150, 3000.00, 20.00, 4.5, NOW() - INTERVAL '30 days', NOW(), NOW() - INTERVAL '1 hour'),
(2, 2, 200, 4000.00, 20.00, 4.2, NOW() - INTERVAL '30 days', NOW(), NOW() - INTERVAL '1 hour'),
(3, 3, 100, 2500.00, 25.00, 4.7, NOW() - INTERVAL '30 days', NOW(), NOW() - INTERVAL '1 hour'),
(4, 4, 80, 1600.00, 20.00, 4.0, NOW() - INTERVAL '30 days', NOW(), NOW() - INTERVAL '1 hour'),
(5, 5, 120, 3600.00, 30.00, 4.8, NOW() - INTERVAL '30 days', NOW(), NOW() - INTERVAL '1 hour');

-- Disputes
INSERT INTO disputes (id, order_id, customer_id, reason, status, resolution, resolved_by, created_at, resolved_at) VALUES
(1, 1, 1, 'Item not received', 'open', NULL, NULL, NOW() - INTERVAL '2 days', NULL),
(2, 2, 2, 'Wrong item delivered', 'resolved', 'Refund issued', 1, NOW() - INTERVAL '1 day', NOW() - INTERVAL '12 hours'),
(3, 3, 1, 'Food quality issue', 'open', NULL, NULL, NOW() - INTERVAL '12 hours', NULL);

-- Support Tickets Admin
INSERT INTO support_tickets_admin (id, user_id, subject, description, status, priority, assigned_to, created_at, resolved_at) VALUES
(1, 100, 'Order Issue', 'My order was delivered late', 'open', 'medium', NULL, NOW() - INTERVAL '2 days', NULL),
(2, 101, 'Refund Request', 'Request refund for cancelled order', 'open', 'high', NULL, NOW() - INTERVAL '1 day', NULL),
(3, 102, 'Account Issue', 'Cannot login to account', 'resolved', 'low', 2, NOW() - INTERVAL '3 days', NOW() - INTERVAL '2 days'),
(4, 103, 'Payment Problem', 'Double charged for single order', 'open', 'medium', NULL, NOW() - INTERVAL '12 hours', NULL);

-- DLQ Events
INSERT INTO dlq_events (id, topic, payload, error, attempts, status, created_at, processed_at) VALUES
(1, 'order.created', '{"order_id": 999, "customer_id": 500}', 'timeout', 3, 'pending', NOW() - INTERVAL '1 day', NULL),
(2, 'payment.processed', '{"payment_id": 888, "amount": 500}', 'validation failed', 5, 'skipped', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
(3, 'delivery.assigned', '{"delivery_id": 777, "agent_id": 300}', 'network error', 2, 'pending', NOW() - INTERVAL '5 hours', NULL);

-- API Keys Admin
INSERT INTO api_keys_admin (id, name, key_hash, scopes, expires_at, is_active, created_at) VALUES
(1, 'Partner API', '$2a$10$hashedkey1', 'read:orders,write:orders', NOW() + INTERVAL '30 days', true, NOW() - INTERVAL '30 days'),
(2, 'Partner API 2', '$2a$10$hashedkey2', 'read:customers', NOW() + INTERVAL '60 days', true, NOW() - INTERVAL '15 days'),
(3, 'Expired API', '$2a$10$hashedkey3', 'read:all', NOW() - INTERVAL '1 day', false, NOW() - INTERVAL '40 days');

-- Audit Events Admin
INSERT INTO audit_events_admin (id, actor_id, action, resource, metadata, signature, created_at) VALUES
(1, 1, 'login', 'auth', '{"ip": "192.168.1.1"}', 'sig_001', NOW() - INTERVAL '2 days'),
(2, 2, 'order_view', 'orders', '{"order_id": 5}', 'sig_002', NOW() - INTERVAL '1 day'),
(3, 1, 'user_update', 'users', '{"user_id": 3}', 'sig_003', NOW() - INTERVAL '5 hours'),
(4, 3, 'dispute_resolve', 'disputes', '{"dispute_id": 2}', 'sig_004', NOW() - INTERVAL '2 hours');

GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;