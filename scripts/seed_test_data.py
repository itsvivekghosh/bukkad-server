#!/usr/bin/env python3
"""
Comprehensive test data seeding script for Bhukkad backend.
Seeds all data required by the Postman collection (563 requests).
"""

import os
import sys
import json
import uuid
import hashlib
import random
from datetime import datetime, timedelta

# Add project root to path
sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

import psycopg2
from psycopg2.extras import RealDictCursor

# Database connection
DB_CONFIG = {
    'host': 'localhost',
    'port': 5432,
    'database': 'bhukkad',
    'user': 'bhukkad',
    'password': 'bhukkad',
}

# Test data storage
TEST_DATA = {}

def get_conn():
    return psycopg2.connect(**DB_CONFIG)

def hash_password(password):
    """Hash password using bcrypt (simplified for seeding)"""
    import bcrypt
    return bcrypt.hashpw(password.encode(), bcrypt.gensalt()).decode()

def seed_users(cur):
    """Seed test users for all roles"""
    users = {}
    roles = ['customer', 'owner', 'admin', 'agent']
    
    for role in roles:
        email = f"test_{role}@example.com"
        password = "TestPass123!"
        phone = f"98765432{random.randint(10,99)}{hash(role) % 100:02d}"
        
        user_id = str(uuid.uuid4())
        user_id_bigint = random.randint(100000, 999999)
        
        cur.execute("""
            INSERT INTO users (id, id_uuid, email, phone, password_hash, first_name, last_name, is_active, is_verified, created_at, updated_at)
            VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, NOW(), NOW())
            ON CONFLICT (email) DO UPDATE SET 
                id = EXCLUDED.id,
                id_uuid = EXCLUDED.id_uuid,
                phone = EXCLUDED.phone,
                password_hash = EXCLUDED.password_hash
            RETURNING id
        """, (user_id_bigint, user_id, email, phone, hash_password("TestPass123!"), "Test", role.capitalize(), True, True))
        
        # Store for later use
        users[role] = {
            'id': user_id,
            'id_bigint': user_id_bigint,
            'email': email,
            'password': 'TestPass123!',
            'token': None  # Will be filled after login
        }
        
        # Also add to customer_identity_map
        cur.execute("""
            INSERT INTO customer_identity_map (identity_user_id, legacy_customer_id)
            VALUES (%s, %s)
            ON CONFLICT (identity_user_id) DO NOTHING
        """, (user_id, user_id_bigint))
    
    TEST_DATA['users'] = users
    return users

def get_restaurant_bigint_id(cur, restaurant_uuid):
    """Get the BIGINT legacy_id for a restaurant UUID"""
    cur.execute("SELECT legacy_id FROM restaurants WHERE id = %s", (restaurant_uuid,))
    row = cur.fetchone()
    if row and row['legacy_id']:
        return row['legacy_id']
    return 1  # fallback

def seed_cuisines(cur):
    """Seed cuisines"""
    cuisines = [
        ('Indian', 0),
        ('Chinese', 1),
        ('Italian', 2),
        ('Mexican', 3),
        ('Thai', 4),
    ]
    
    cuisine_ids = {}
    for i, (name, display_order) in enumerate(cuisines):
        cuisine_id = str(uuid.uuid4())
        cur.execute("""
            INSERT INTO cuisines (id, name, is_active, display_order, created_at, updated_at)
            VALUES (%s, %s, %s, %s, NOW(), NOW())
            ON CONFLICT (name) DO UPDATE SET id = EXCLUDED.id
            RETURNING id
        """, (cuisine_id, name, True, display_order))
        cuisine_ids[name] = cuisine_id
    
    TEST_DATA['cuisines'] = cuisine_ids
    return cuisine_ids

def seed_restaurants(cur, owner_id, count=1000):
    """Seed test restaurants"""
    restaurants = []
    # Get the owner's UUID (id_uuid) from users table
    cur.execute("SELECT id_uuid FROM users WHERE email = 'test_owner@example.com'")
    row = cur.fetchone()
    if not row:
        raise Exception("Owner user not found")
    owner_uuid = row['id_uuid']
    
    cities = ["Bangalore", "Mumbai", "Delhi", "Hyderabad", "Chennai", "Pune", "Kolkata"]
    states = ["Karnataka", "Maharashtra", "Delhi", "Telangana", "Tamil Nadu", "West Bengal"]
    
    for i in range(count):
        rest_id = str(uuid.uuid4())
        city = cities[i % len(cities)]
        state = states[i % len(states)]
        pincode = f"{560000 + (i % 100)}"
        cur.execute("""
            INSERT INTO restaurants (id, owner_id, name, description, address, phone,
                latitude, longitude, is_open, is_active, commission_rate, city, state, pincode,
                created_at, updated_at)
            VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, NOW(), NOW())
            ON CONFLICT (id) DO NOTHING
            RETURNING id
        """, (
            rest_id, owner_uuid, f"Restaurant {i+1}", f"Description for restaurant {i+1}",
            f"{i+1}23 Test Street, {city}", f"98765432{i % 100:02d}",
            12.9716 + (i * 0.001), 77.5946 + (i * 0.001), True, True, 20.0, city, state, pincode
        ))
        restaurants.append(rest_id)
    
    TEST_DATA['restaurants'] = restaurants
    return restaurants

def seed_menu_categories(cur, restaurant_id):
    """Seed menu categories"""
    categories = [
        ("Main Course", 1),
        ("Appetizers", 2),
        ("Desserts", 3),
        ("Beverages", 4),
    ]
    
    cat_ids = {}
    for name, order in categories:
        cat_id = str(uuid.uuid4())
        cur.execute("""
            INSERT INTO menu_categories (id, restaurant_id, name, display_order, is_active, created_at, updated_at)
            VALUES (%s, %s, %s, %s, %s, NOW(), NOW())
            ON CONFLICT (id) DO NOTHING
            RETURNING id
        """, (cat_id, restaurant_id, name, order, True))
        cat_ids[name] = cat_id
    
    TEST_DATA['menu_categories'] = cat_ids
    return cat_ids

def seed_menu_items(cur, restaurant_id, cat_ids):
    """Seed menu items"""
    items = [
        ("Test Biryani", "Delicious biryani", 249.00, False, "Main Course"),
        ("Butter Chicken", "Creamy tomato curry", 299.00, False, "Main Course"),
        ("Paneer Tikka", "Grilled cottage cheese", 199.00, True, "Appetizers"),
        ("Gulab Jamun", "Sweet milk balls", 99.00, True, "Desserts"),
        ("Masala Chai", "Spiced tea", 49.00, True, "Beverages"),
    ]
    
    item_ids = {}
    for name, desc, price, is_veg, cat_name in items:
        item_id = str(uuid.uuid4())
        cur.execute("""
            INSERT INTO menu_items (id, restaurant_id, name, description, price, is_available, is_veg, category_id, created_at, updated_at)
            VALUES (%s, %s, %s, %s, %s, %s, %s, %s, NOW(), NOW())
            ON CONFLICT (id) DO NOTHING
            RETURNING id
        """, (item_id, restaurant_id, name, desc, price, True, is_veg, cat_ids[cat_name]))
        item_ids[name] = item_id
    
    TEST_DATA['menu_items'] = item_ids
    return item_ids

def seed_addresses(cur, user_ids):
    """Seed user addresses"""
    for role, user_data in user_ids.items():
        user_id = user_data['id_bigint']
        cur.execute("""
            INSERT INTO user_addresses (user_id, type, label, address_line1, city, state, country, postal_code, is_default, created_at, updated_at)
            VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, NOW(), NOW())
            ON CONFLICT DO NOTHING
        """, (user_id, 'HOME', 'Home', '123 Test Street', 'Bangalore', 'Karnataka', 'India', '560001', True))

def seed_coupons(cur, restaurant_id):
    """Seed coupons"""
    coupons = [
        ("SAVE10", "PERCENTAGE", 10.00, 100.00, 50.00),
        ("FLAT50", "FLAT", 50.00, 200.00, 50.00),
        ("WELCOME20", "PERCENTAGE", 20.00, 150.00, 100.00),
    ]
    
    coupon_ids = {}
    for code, dtype, dval, min_amt, max_amt in coupons:
        coupon_id = random.randint(1000, 9999)
        cur.execute("""
            INSERT INTO coupons (id, code, discount_type, discount_value, min_order_amount, max_discount_amount, 
                is_active, expires_at, description, minimum_order_amount, maximum_discount_amount, 
                per_user_limit, active, restaurant_id, version, usage_limit, used_count, valid_from, valid_until, created_at)
            VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, NOW())
            ON CONFLICT (code) DO NOTHING
            RETURNING id
        """, (
            coupon_id, code, dtype, dval, min_amt, max_amt,
            True, datetime.now() + timedelta(days=30), f"{code} discount",
            min_amt, max_amt, 1, True, 1, 0, 100, 0,
            datetime.now(), datetime.now() + timedelta(days=30)
        ))
        coupon_ids[code] = coupon_id
    
    TEST_DATA['coupons'] = coupon_ids
    return coupon_ids

def seed_cities_and_zones(cur):
    """Seed cities and delivery zones"""
    # Cities
    cities = [
        ("Bangalore", "INR", "Asia/Kolkata"),
        ("Mumbai", "INR", "Asia/Kolkata"),
        ("Delhi", "INR", "Asia/Kolkata"),
    ]
    
    city_ids = {}
    for name, currency, tz in cities:
        cur.execute("""
            INSERT INTO city_configs (city_name, currency, timezone, created_at)
            VALUES (%s, %s, %s, NOW())
            ON CONFLICT (city_name) DO NOTHING
            RETURNING id
        """, (name, currency, tz))
        row = cur.fetchone()
        if row:
            city_ids[name] = row['id']
        else:
            cur.execute("SELECT id FROM city_configs WHERE city_name = %s", (name,))
            row = cur.fetchone()
            if row:
                city_ids[name] = row['id']
    
    # Delivery zones
    for city_name, city_id in city_ids.items():
        cur.execute("""
            INSERT INTO delivery_zones (name, is_active, created_at)
            VALUES (%s, %s, NOW())
            ON CONFLICT (name) DO NOTHING
            RETURNING id
        """, (f"{city_name} Central", True))
    
    TEST_DATA['cities'] = city_ids
    return city_ids

def seed_delivery_agents(cur, city_ids):
    """Seed delivery agents"""
    for city_name, city_id in city_ids.items():
        cur.execute("""
            INSERT INTO delivery_agents (name, phone_number, user_id, is_online, is_active, vehicle_type, current_lat, current_lng, created_at, updated_at)
            VALUES (%s, %s, %s, %s, %s, %s, %s, %s, NOW(), NOW())
            ON CONFLICT (phone_number) DO NOTHING
        """, (f"Agent {city_name}", f"987654321{random.randint(100,999)}", 1, True, True, "motorcycle", 12.9716, 77.5946))

def seed_order_etas(cur):
    """Seed order ETAs for testing"""
    # Get restaurant legacy_id (BIGINT) for restaurant_id
    cur.execute("SELECT legacy_id FROM restaurants WHERE id = %s", (TEST_DATA['restaurants'][0],))
    row = cur.fetchone()
    restaurant_bigint_id = row['legacy_id'] if row else 1
    
    # Create sample order_etas entries
    for i in range(5):
        order_id = random.randint(10000, 99999)
        cur.execute("""
            INSERT INTO order_etas (id, order_id, restaurant_id, eta_minutes, confidence_low, confidence_high, calculated_at, factors, created_at, updated_at)
            VALUES (%s, %s, %s, %s, %s, %s, NOW(), %s, NOW(), NOW())
            ON CONFLICT (id) DO NOTHING
        """, (
            i+1, order_id, restaurant_bigint_id,
            30, 25, 35, '{"traffic": "normal", "weather": "clear"}'
        ))

def seed_delivery_truth(cur):
    """Seed delivery truth data"""
    for i in range(3):
        order_id = random.randint(10000, 99999)
        cur.execute("""
            INSERT INTO delivery_truth_orders (id, order_id, restaurant_id, actual_eta_minutes, predicted_eta_minutes, 
                traffic_condition, weather_condition, delivery_partner_id, created_at)
            VALUES (%s, %s, %s, %s, %s, %s, %s, %s, NOW())
            ON CONFLICT (id) DO NOTHING
        """, (i+1, order_id, list(TEST_DATA['restaurants'])[0] if TEST_DATA.get('restaurants') else str(uuid.uuid4()),
            32, 30, 'normal', 'clear', str(uuid.uuid4())))

def main():
    print("Starting comprehensive test data seeding...")
    
    conn = get_conn()
    conn.autocommit = False
    cur = conn.cursor(cursor_factory=RealDictCursor)
    
    try:
        # Seed in dependency order
        print("1. Seeding users...")
        users = seed_users(cur)
        
        print("2. Seeding cuisines...")
        seed_cuisines(cur)
        
        print("3. Seeding restaurants...")
        owner_id = users['owner']['id_bigint']
        restaurants = seed_restaurants(cur, owner_id, count=1000)
        
        print("4. Seeding menu categories (for first restaurant, reused across all)...")
        cat_ids = seed_menu_categories(cur, restaurants[0])
        
        print("5. Seeding menu items (sample restaurants for load testing)...")
        # Seed menu items for first 50 restaurants to keep load test data manageable
        for i, rest_id in enumerate(restaurants[:50]):
            seed_menu_items(cur, rest_id, cat_ids)
            if (i + 1) % 10 == 0:
                print(f"   Seeded menu items for {i + 1}/50 restaurants")
                conn.commit()
        
        print("6. Seeding addresses...")
        user_ids = {r: {'id_bigint': u['id_bigint']} for r, u in users.items()}
        seed_addresses(cur, user_ids)
        
        print("7. Seeding coupons...")
        restaurant_bigint_id = get_restaurant_bigint_id(cur, restaurants[0])
        seed_coupons(cur, restaurant_bigint_id)
        
        print("8. Seeding cities and zones...")
        city_ids = seed_cities_and_zones(cur)
        
        print("9. Seeding delivery agents...")
        seed_delivery_agents(cur, city_ids)
        
        print("10. Seeding order ETAs...")
        seed_order_etas(cur)
        
        # print("11. Seeding delivery truth...")
        # seed_delivery_truth(cur)  # Table doesn't exist yet
        
        conn.commit()
        print("\n✅ All test data seeded successfully!")
        print(f"Users: {list(users.keys())}")
        print(f"Restaurants: {len(restaurants)}")
        print(f"Menu items: {len(TEST_DATA.get('menu_items', {}))}")
        print(f"Coupons: {len(TEST_DATA.get('coupons', {}))}")
        print(f"Cities: {len(city_ids)}")
        
    except Exception as e:
        conn.rollback()
        print(f"❌ Error: {e}")
        import traceback
        traceback.print_exc()
        sys.exit(1)
    finally:
        cur.close()
        conn.close()

if __name__ == "__main__":
    main()
