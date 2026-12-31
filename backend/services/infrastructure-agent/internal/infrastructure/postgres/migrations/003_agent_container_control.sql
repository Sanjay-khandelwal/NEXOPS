ALTER TABLE agent_enrollment_tokens
    ADD COLUMN container_control_enabled BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE managed_agents
    ADD COLUMN container_control_enabled BOOLEAN NOT NULL DEFAULT FALSE;
