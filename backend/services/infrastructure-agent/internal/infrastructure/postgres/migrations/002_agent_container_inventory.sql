ALTER TABLE managed_agents
    ADD COLUMN container_inventory JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN container_inventory_at TIMESTAMPTZ;
