-- Catalog Service Database Schema
-- Matches Go structs in services/catalog/internal/entity/*.go
-- No duplicate table definitions, proper FK ordering

-- Drop existing tables in reverse dependency order
DROP TABLE IF EXISTS menu_version_items CASCADE;
DROP TABLE IF EXISTS menu_versions CASCADE;
DROP TABLE IF EXISTS reviews CASCADE;
DROP TABLE IF EXISTS menu_items CASCADE;
DROP TABLE IF EXISTS menu_categories CASCADE;
DROP TABLE IF EXISTS categories CASCADE;
DROP TABLE IF EXISTS restaurants CASCADE;
DROP TABLE IF EXISTS cuisines CASCADE;
DROP TABLE IF EXISTS promo_banners CASCADE;
DROP TABLE IF EXISTS promotion_campaigns CASCADE;
DROP TABLE IF EXISTS dynamic_pricing_rules CASCADE;
DROP TABLE IF EXISTS inventory_alerts CASCADE;
DROP TABLE IF EXISTS menu_customizations CASCADE;
DROP TABLE IF EXISTS customization_options CASCADE;
DROP TABLE IF EXISTS experiment_exposures CASCADE;
DROP TABLE IF EXISTS menu_version_items CASCADE;
DROP TABLE IF EXISTS menu_version_items CASCADE;

-- Cuisines (no dependencies)
CREATE TABLE cuisines (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Restaurants (references cuisines)
CREATE TABLE restaurants (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    cuisine_id BIGINT REFERENCES cuisines(id),
    address TEXT,
    phone VARCHAR(50),
    image_url TEXT,
    opening_time VARCHAR(10),
    closing_time VARCHAR(10),
    is_active BOOLEAN DEFAULT true,
    is_open BOOLEAN DEFAULT false,
    is_pure_veg BOOLEAN DEFAULT false,
    avg_rating DECIMAL(3,2) DEFAULT 0.0,
    total_reviews INTEGER DEFAULT 0,
    average_delivery_time INTEGER DEFAULT 0,
    minimum_order_amount DECIMAL(10,2) DEFAULT 0.0,
    delivery_fee DECIMAL(10,2) DEFAULT 0.0,
    free_delivery_available BOOLEAN DEFAULT false,
    free_delivery_above DECIMAL(10,2) DEFAULT 0.0,
    commission_percent DECIMAL(5,2) DEFAULT 0.0,
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    delivery_radius_km INTEGER DEFAULT 0,
    owner_id BIGINT,
    license_number VARCHAR(100),
    fssai_number VARCHAR(100),
    busy_mode BOOLEAN DEFAULT false,
    busy_until VARCHAR(50),
    extra_prep_minutes INTEGER DEFAULT 0,
    onboarding_status VARCHAR(50),
    onboarding_rejection_reason TEXT,
    tenant_id BIGINT,
    features TEXT[],
    virtual_brand_name VARCHAR(255),
    gallery_images TEXT[],
    food_types TEXT[],
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Menu Categories (references restaurants)
CREATE TABLE menu_categories (
    id BIGSERIAL PRIMARY KEY,
    restaurant_id BIGINT NOT NULL REFERENCES restaurants(id),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    display_order INTEGER DEFAULT 0,
    active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Menu Items (references restaurants, menu_categories)
CREATE TABLE menu_items (
    id BIGSERIAL PRIMARY KEY,
    restaurant_id BIGINT NOT NULL REFERENCES restaurants(id),
    category_id BIGINT REFERENCES menu_categories(id),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    price DECIMAL(10,2) NOT NULL,
    category VARCHAR(100),
    is_available BOOLEAN DEFAULT true,
    is_veg BOOLEAN DEFAULT false,
    is_spicy BOOLEAN DEFAULT false,
    image_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Reviews (references restaurants, menu_items)
CREATE TABLE reviews (
    id BIGSERIAL PRIMARY KEY,
    restaurant_id BIGINT NOT NULL REFERENCES restaurants(id),
    menu_item_id BIGINT REFERENCES menu_items(id),
    customer_id VARCHAR(100) NOT NULL,
    rating INTEGER CHECK (rating BETWEEN 1 AND 5),
    comment TEXT,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Customization Choices
CREATE TABLE customization_choices (
    id BIGSERIAL PRIMARY KEY,
    menu_item_id BIGINT REFERENCES menu_items(id),
    name VARCHAR(100) NOT NULL,
    is_required BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Customization Options
CREATE TABLE customization_options (
    id BIGSERIAL PRIMARY KEY,
    choice_id BIGINT REFERENCES customization_choices(id),
    label VARCHAR(100) NOT NULL,
    price_delta DECIMAL(10,2) DEFAULT 0.0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Dynamic Pricing Rules
CREATE TABLE dynamic_pricing_rules (
    id BIGSERIAL PRIMARY KEY,
    restaurant_id BIGINT REFERENCES restaurants(id),
    rule_name VARCHAR(100),
    rule_type VARCHAR(50),
    condition_json TEXT,
    adjustment_type VARCHAR(50),
    adjustment_value DECIMAL(10,2),
    priority INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Experiment Exposures
CREATE TABLE experiment_exposures (
    id BIGSERIAL PRIMARY KEY,
    experiment_key VARCHAR(100) NOT NULL,
    user_id BIGINT NOT NULL,
    variant VARCHAR(50) NOT NULL,
    bucket INTEGER NOT NULL,
    exposed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Inventory Alerts
CREATE TABLE inventory_alerts (
    id BIGSERIAL PRIMARY KEY,
    menu_item_id BIGINT REFERENCES menu_items(id),
    threshold INTEGER,
    current_stock INTEGER,
    alert_type VARCHAR(50),
    is_active BOOLEAN DEFAULT true,
    acknowledged_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Menu Versions
CREATE TABLE menu_versions (
    id BIGSERIAL PRIMARY KEY,
    restaurant_id BIGINT NOT NULL REFERENCES restaurants(id),
    version_number INTEGER NOT NULL,
    status VARCHAR(50) DEFAULT 'draft',
    published_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Menu Version Items
CREATE TABLE menu_version_items (
    id BIGSERIAL PRIMARY KEY,
    menu_version_id BIGINT REFERENCES menu_versions(id),
    menu_item_id BIGINT REFERENCES menu_items(id),
    action VARCHAR(50) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Promo Banners
CREATE TABLE promo_banners (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255),
    image_url TEXT,
    target_url TEXT,
    start_date TIMESTAMP WITH TIME ZONE,
    end_date TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT true,
    display_order INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Promotion Campaigns
CREATE TABLE promotion_campaigns (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    discount_type VARCHAR(50),
    discount_value DECIMAL(10,2),
    start_date TIMESTAMP WITH TIME ZONE,
    end_date TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT true,
    budget BIGINT,
    used_budget BIGINT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Menu Customizations
CREATE TABLE menu_customizations (
    id BIGSERIAL PRIMARY KEY,
    menu_item_id BIGINT REFERENCES menu_items(id),
    name VARCHAR(100) NOT NULL,
    is_required BOOLEAN DEFAULT false,
    min_selections INTEGER DEFAULT 0,
    max_selections INTEGER DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Customization Options
CREATE INDEX idx_restaurants_cuisine ON restaurants(cuisine_id);
CREATE INDEX idx_menu_items_restaurant ON menu_items(restaurant_id);
CREATE INDEX idx_menu_items_category ON menu_items(category);
CREATE INDEX idx_reviews_restaurant ON reviews(restaurant_id);
CREATE INDEX idx_reviews_customer ON reviews(customer_id);
CREATE INDEX idx_menu_items_restaurant ON menu_items(restaurant_id);
CREATE INDEX idx_menu_items_category ON menu_items(category);
CREATE INDEX idx_menu_items_available ON menu_items(is_available);
CREATE INDEX idx_menu_categories_restaurant ON menu_categories(restaurant_id);
CREATE INDEX idx_promo_banners_active ON promo_banners(is_active);
CREATE INDEX idx_promo_banners_dates ON promo_banners(start_date, end_date);
CREATE INDEX idx_promotion_campaigns_active ON promotion_campaigns(is_active);
CREATE INDEX idx_promotion_campaigns_dates ON promotion_campaigns(start_date, end_date);
CREATE INDEX idx_dynamic_pricing_restaurant ON dynamic_pricing_rules(restaurant_id);
CREATE INDEX idx_inventory_alerts_menu_item ON inventory_alerts(menu_item_id);
CREATE INDEX idx_menu_versions_restaurant ON menu_versions(restaurant_id);

-- Grant permissions
GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;