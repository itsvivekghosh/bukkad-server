-- Delivery assignments (order -> agent dispatch).
-- Column order matters: internal/repository/delivery scanAssignments uses
-- positional SELECT * scans (id, order_id, agent_id, status, assigned_at,
-- picked_up_at, delivered_at, created_at). Do not add columns in between.
CREATE TABLE IF NOT EXISTS delivery_assignments (
    id          BIGSERIAL PRIMARY KEY,
    order_id    BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    agent_id    BIGINT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'ASSIGNED',
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    picked_up_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_delivery_assignments_agent_status
    ON delivery_assignments (agent_id, status);
CREATE INDEX IF NOT EXISTS idx_delivery_assignments_order
    ON delivery_assignments (order_id);
CREATE INDEX IF NOT EXISTS idx_delivery_assignments_status
    ON delivery_assignments (status);
