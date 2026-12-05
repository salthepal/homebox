-- +goose Up
-- Recurring maintenance (X8). Each active schedule keeps one open upstream scheduled
-- maintenance entry (current_entry_id) and creates the next one when it is completed.
-- group_id, entity_id and current_entry_id are plain UUIDs with no foreign keys (R4).
CREATE TABLE IF NOT EXISTS x_maintenance_schedules (
    id                  TEXT PRIMARY KEY,
    group_id            TEXT         NOT NULL,
    entity_id           TEXT         NOT NULL,
    name                VARCHAR(255) NOT NULL,
    description         TEXT         NOT NULL DEFAULT '',
    est_cost            REAL,
    interval_n          INTEGER      NOT NULL,
    interval_unit       VARCHAR(10)  NOT NULL,
    anchor              VARCHAR(12)  NOT NULL DEFAULT 'completion',
    anchor_date         DATE         NOT NULL,
    next_date           DATE         NOT NULL,
    current_entry_id    TEXT,
    last_completed_date DATE,
    active              BOOLEAN      NOT NULL DEFAULT 1,
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT x_maintenance_schedules_interval_chk CHECK (interval_n BETWEEN 1 AND 999),
    CONSTRAINT x_maintenance_schedules_unit_chk CHECK (interval_unit IN ('day', 'week', 'month', 'year')),
    CONSTRAINT x_maintenance_schedules_anchor_chk CHECK (anchor IN ('completion', 'fixed'))
);
CREATE INDEX IF NOT EXISTS x_maintenance_schedules_group_active_idx ON x_maintenance_schedules (group_id, active);
CREATE INDEX IF NOT EXISTS x_maintenance_schedules_entity_idx ON x_maintenance_schedules (entity_id);

-- +goose Down
DROP TABLE IF EXISTS x_maintenance_schedules;
