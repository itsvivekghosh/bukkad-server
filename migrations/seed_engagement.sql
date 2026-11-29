-- Engagement Service Seed Data

-- Posts
INSERT INTO posts (id, user_id, restaurant_id, content, image_url, visibility, like_count, comment_count, is_converted, created_at, updated_at) VALUES
(1, 1, 1, 'Amazing pizza at Pizza Palace!', 'https://example.com/post1.jpg', 'public', 5, 3, false, NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days'),
(2, 2, 2, 'Great burgers!', 'https://example.com/post2.jpg', 'public', 3, 1, false, NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
(3, 3, 3, 'Authentic Indian food', 'https://example.com/post3.jpg', 'public', 2, 0, false, NOW() - INTERVAL '12 hours', NOW() - INTERVAL '12 hours');

-- Post Likes
INSERT INTO post_likes (id, post_id, user_id, created_at) VALUES
(1, 1, 2, NOW() - INTERVAL '2 days'),
(2, 1, 3, NOW() - INTERVAL '2 days'),
(3, 2, 1, NOW() - INTERVAL '1 day'),
(4, 3, 1, NOW() - INTERVAL '12 hours');

-- Post Comments
INSERT INTO post_comments (id, post_id, user_id, content, created_at) VALUES
(1, 1, 2, 'Looks delicious!', NOW() - INTERVAL '2 days'),
(2, 1, 3, 'Where is this?', NOW() - INTERVAL '2 days'),
(3, 2, 1, 'I love their burgers too', NOW() - INTERVAL '1 day');

-- Loyalty Point Balances
INSERT INTO loyalty_point_balances (id, customer_id, points, lifetime_points, tier, created_at, updated_at) VALUES
(1, 1, 100, 500, 'bronze', NOW(), NOW()),
(2, 2, 200, 800, 'bronze', NOW(), NOW()),
(3, 3, 50, 300, 'bronze', NOW(), NOW());

-- Loyalty Points Ledger
INSERT INTO loyalty_points_ledger (id, customer_id, points, transaction_type, reference_id, description, created_at) VALUES
(1, 1, 100, 'earned', 1, 'Points earned from order #1', NOW() - INTERVAL '2 days'),
(2, 2, 200, 'earned', 2, 'Points earned from order #2', NOW() - INTERVAL '1 day'),
(3, 3, 50, 'earned', 3, 'Points earned from order #3', NOW() - INTERVAL '12 hours');

-- Referrals
INSERT INTO referrals (id, referrer_id, referee_id, referred_id, code, reward, reward_amount, status, created_at) VALUES
(1, 1, 2, 2, 'REF123', 50, 50.00, 'completed', NOW() - INTERVAL '5 days'),
(2, 2, 3, 3, 'REF456', 50, 50.00, 'pending', NOW() - INTERVAL '2 days');

-- Affiliate Codes
INSERT INTO affiliate_codes (id, code, affiliate_id, commission_rate, is_active, created_at) VALUES
(1, 'AFF100', 1, 10.00, true, NOW() - INTERVAL '10 days'),
(2, 'AFF200', 2, 15.00, true, NOW() - INTERVAL '5 days');

-- Affiliate Referrals
INSERT INTO affiliate_referrals (id, affiliate_id, referee_id, code, commission_earned, status, created_at) VALUES
(1, 1, 2, 'AFF100', 5.00, 'paid', NOW() - INTERVAL '9 days'),
(2, 2, 3, 'AFF200', 7.50, 'pending', NOW() - INTERVAL '4 days');

-- Notifications
INSERT INTO notifications (id, user_id, title, body, type, reference_id, reference_type, read, is_read, created_at) VALUES
(1, 1, 'Order Confirmed', 'Your order #1 has been confirmed', 'order', 1, 'order', true, true, NOW() - INTERVAL '2 days'),
(2, 2, 'Order Placed', 'Your order #2 has been placed', 'order', 2, 'order', true, true, NOW() - INTERVAL '1 day'),
(3, 1, 'Promo Alert', 'New summer promotion available', 'promo', NULL, NULL, false, false, NOW() - INTERVAL '1 hour');

-- Chat Sessions
INSERT INTO chat_sessions (id, user_id, agent_id, status, priority, subject, created_at, updated_at) VALUES
(1, 1, 2, 'active', 'medium', 'Order inquiry', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
(2, 2, NULL, 'waiting', 'low', 'General inquiry', NOW() - INTERVAL '5 hours', NOW() - INTERVAL '5 hours');

-- Chat Session Messages
INSERT INTO chat_session_messages (id, session_id, sender_id, content, message_type, attachment_url, sender_role, created_at) VALUES
(1, 1, 1, 'Hello, I have a question about my order', 'text', NULL, 'customer', NOW() - INTERVAL '1 day'),
(2, 1, 2, 'Sure, how can I help you?', 'text', NULL, 'agent', NOW() - INTERVAL '1 day'),
(3, 2, 2, 'Hi, I need help with delivery', 'text', NULL, 'customer', NOW() - INTERVAL '5 hours');

-- Fraud Cases
INSERT INTO fraud_cases (id, user_id, event_type, risk_score, status, assigned_to, resolution, detection_method, confidence_level, fraud_type, flags_found, created_at, resolved_at) VALUES
(1, 1, 'suspicious_order', 75, 'open', NULL, NULL, 'pattern_detection', 85, 'payment_fraud', 3, NOW() - INTERVAL '1 day', NULL),
(2, 3, 'account_takeover', 60, 'review', NULL, NULL, 'behavioral_analysis', 70, 'account_fraud', 2, NOW() - INTERVAL '6 hours', NULL);

-- Fraud Scores
INSERT INTO fraud_scores (id, user_id, score, risk_level, entity_id, entity_type, level, factors, created_at) VALUES
(1, 1, 75, 'medium', 1, 'order', 'medium', '{"velocity": 3, "location": "new"}', NOW() - INTERVAL '1 day'),
(2, 3, 60, 'low', 3, 'account', 'low', '{"velocity": 1}', NOW() - INTERVAL '6 hours');

-- Fraud Alerts
INSERT INTO fraud_alerts (id, user_id, event_type, risk_score, status, created_at) VALUES
(1, 1, 'large_order', 80, 'open', NOW() - INTERVAL '1 day'),
(2, 3, 'multiple_orders', 65, 'review', NOW() - INTERVAL '6 hours');

-- Surveys
INSERT INTO surveys (id, title, questions, is_active, created_at) VALUES
(1, 'Delivery Experience', '{"questions": [{"id": 1, "text": "How was delivery time?", "type": "rating"}, {"id": 2, "text": "How was food quality?", "type": "rating"}]}', true, NOW() - INTERVAL '5 days'),
(2, 'Food Quality', '{"questions": [{"id": 1, "text": "Rate the taste", "type": "rating"}, {"id": 2, "text": "Rate the packaging", "type": "rating"}]}', true, NOW() - INTERVAL '3 days');

-- Survey Responses
INSERT INTO survey_responses (id, survey_id, user_id, answers, created_at) VALUES
(1, 1, 1, '{"1": 5, "2": 4}', NOW() - INTERVAL '5 days'),
(2, 2, 2, '{"1": 4, "2": 5}', NOW() - INTERVAL '3 days');

-- Trending Dishes
INSERT INTO trending_dishes (id, dish_name, restaurant_id, order_count, period_start, period_end, created_at) VALUES
(1, 'Margherita Pizza', 1, 50, NOW() - INTERVAL '7 days', NOW(), NOW() - INTERVAL '7 days'),
(2, 'Classic Cheeseburger', 2, 40, NOW() - INTERVAL '7 days', NOW(), NOW() - INTERVAL '7 days'),
(3, 'Chicken Tikka Masala', 3, 30, NOW() - INTERVAL '7 days', NOW(), NOW() - INTERVAL '7 days');

-- Support Tickets
INSERT INTO support_tickets (id, user_id, subject, description, status, priority, assigned_to, created_at, resolved_at) VALUES
(1, 1, 'Order Issue', 'My order was delivered late', 'open', 'medium', NULL, NOW() - INTERVAL '1 day', NULL),
(2, 2, 'Refund Request', 'Request refund for cancelled order', 'open', 'high', NULL, NOW() - INTERVAL '12 hours', NULL),
(3, 3, 'Account Issue', 'Cannot login to account', 'resolved', 'low', 2, NOW() - INTERVAL '3 days', NOW() - INTERVAL '2 days');

GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;