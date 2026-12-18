-- Core catalog tables referenced by Go repositories but absent from the
-- consolidated Java baseline (001). Derived from repository SQL + models.

CREATE TABLE IF NOT EXISTS categories (
    id UUID PRIMARY KEY,
    restaurant_id UUID NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    image_url TEXT,
    sort_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_categories_restaurant_id ON categories(restaurant_id);

CREATE TABLE IF NOT EXISTS experiments (
    id UUID PRIMARY KEY,
    experiment_key TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    variants TEXT[] NOT NULL DEFAULT '{}',
    traffic_split INT[] NOT NULL DEFAULT '{}',
    is_active BOOLEAN NOT NULL DEFAULT true,
    start_date TIMESTAMPTZ,
    end_date TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS restaurant_experiments (
    id UUID PRIMARY KEY,
    experiment_key TEXT NOT NULL,
    user_id UUID NOT NULL,
    variant TEXT NOT NULL DEFAULT '',
    bucket INT NOT NULL DEFAULT 0,
    exposed_at TIMESTAMPTZ,
    UNIQUE (experiment_key, user_id)
);

CREATE TABLE IF NOT EXISTS experiment_assignments (
    id UUID PRIMARY KEY,
    experiment_key TEXT NOT NULL,
    user_id UUID NOT NULL,
    variant TEXT NOT NULL DEFAULT '',
    bucket INT NOT NULL DEFAULT 0,
    assigned_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (experiment_key, user_id)
);

CREATE TABLE IF NOT EXISTS images (
    id UUID PRIMARY KEY,
    entity_type TEXT NOT NULL DEFAULT '',
    entity_id UUID NOT NULL,
    url TEXT NOT NULL DEFAULT '',
    alt_text TEXT NOT NULL DEFAULT '',
    sort_order INT NOT NULL DEFAULT 0,
    is_primary BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_images_entity ON images(entity_type, entity_id);

CREATE TABLE IF NOT EXISTS inventory (
    id UUID PRIMARY KEY,
    menu_item_id UUID NOT NULL UNIQUE,
    quantity INT NOT NULL DEFAULT 0,
    reserved_qty INT NOT NULL DEFAULT 0,
    low_stock_threshold INT NOT NULL DEFAULT 0,
    is_tracked BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS inventory_reservations (
    id UUID PRIMARY KEY,
    menu_item_id UUID NOT NULL,
    quantity INT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_menu_item ON inventory_reservations(menu_item_id);

CREATE TABLE IF NOT EXISTS stock_reservations (
    id UUID PRIMARY KEY,
    menu_item_id UUID NOT NULL,
    quantity INT NOT NULL DEFAULT 0,
    order_id UUID,
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_stock_reservations_menu_item ON stock_reservations(menu_item_id);

CREATE TABLE IF NOT EXISTS menu_item_variants (
    id UUID PRIMARY KEY,
    menu_item_id UUID NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    price NUMERIC(10,2) NOT NULL DEFAULT 0,
    is_default BOOLEAN NOT NULL DEFAULT false,
    is_active BOOLEAN NOT NULL DEFAULT true,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_menu_item_variants_menu_item ON menu_item_variants(menu_item_id);

CREATE TABLE IF NOT EXISTS promotion_usages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id UUID NOT NULL,
    user_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_promotion_usages_campaign_user ON promotion_usages(campaign_id, user_id);

CREATE TABLE IF NOT EXISTS ratings (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    entity_type TEXT NOT NULL DEFAULT '',
    entity_id UUID NOT NULL,
    rating NUMERIC(3,2) NOT NULL DEFAULT 0,
    title TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL DEFAULT '',
    photos TEXT[] NOT NULL DEFAULT '{}',
    is_verified BOOLEAN NOT NULL DEFAULT false,
    is_anonymous BOOLEAN NOT NULL DEFAULT false,
    helpful_count INT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ratings_entity ON ratings(entity_type, entity_id);

CREATE TABLE IF NOT EXISTS restaurant_promotions (
    id UUID PRIMARY KEY,
    restaurant_id UUID,
    name TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    campaign_type TEXT NOT NULL DEFAULT '',
    discount_percent NUMERIC(10,2) NOT NULL DEFAULT 0,
    flat_discount_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    max_discount_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    min_order_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    free_delivery BOOLEAN NOT NULL DEFAULT false,
    priority INT NOT NULL DEFAULT 0,
    usage_limit INT,
    per_user_limit INT NOT NULL DEFAULT 0,
    buy_quantity INT,
    get_quantity INT,
    get_discount_percent NUMERIC(10,2) NOT NULL DEFAULT 0,
    applicable_menu_item_id UUID,
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_restaurant_promotions_restaurant ON restaurant_promotions(restaurant_id);
