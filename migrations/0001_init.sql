-- 0001_init.sql: Initial schema for community-kitchen platform.
-- Idempotent: uses IF NOT EXISTS so the migration can be run repeatedly.

CREATE TABLE IF NOT EXISTS kitchens (
    id           TEXT PRIMARY KEY,
    name         TEXT NOT NULL,
    address      TEXT NOT NULL DEFAULT '',
    manager_name TEXT NOT NULL DEFAULT '',
    version      INTEGER NOT NULL DEFAULT 1,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS responsible_teams (
    id          TEXT PRIMARY KEY,
    kitchen_id  TEXT NOT NULL REFERENCES kitchens(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    leader_name TEXT NOT NULL DEFAULT '',
    phone       TEXT NOT NULL DEFAULT '',
    version     INTEGER NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_teams_kitchen ON responsible_teams(kitchen_id);

CREATE TABLE IF NOT EXISTS equipment (
    id            TEXT PRIMARY KEY,
    kitchen_id    TEXT NOT NULL REFERENCES kitchens(id) ON DELETE CASCADE,
    team_id       TEXT,
    name          TEXT NOT NULL,
    type          TEXT NOT NULL CHECK (type IN ('oven', 'freezer', 'smoke_hood', 'gas_stove', 'refrigerator')),
    serial_number TEXT NOT NULL DEFAULT '',
    risk_level    TEXT NOT NULL DEFAULT 'none' CHECK (risk_level IN ('low','medium','high','none')),
    status        TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','isolated','repairing','standby','scrapped')),
    location      TEXT NOT NULL DEFAULT '',
    manufacturer  TEXT NOT NULL DEFAULT '',
    notes         TEXT NOT NULL DEFAULT '',
    version       INTEGER NOT NULL DEFAULT 1,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_equipment_kitchen ON equipment(kitchen_id);
CREATE INDEX IF NOT EXISTS idx_equipment_status ON equipment(status);

CREATE TABLE IF NOT EXISTS incidents (
    id              TEXT PRIMARY KEY,
    equipment_id    TEXT NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
    kitchen_id      TEXT NOT NULL REFERENCES kitchens(id) ON DELETE CASCADE,
    reporter_id     TEXT NOT NULL DEFAULT '',
    reporter_name   TEXT NOT NULL DEFAULT '',
    category        TEXT NOT NULL CHECK (category IN ('gas','high_temp','smoke','refrigeration','electrical','other')),
    risk_level      TEXT NOT NULL CHECK (risk_level IN ('low','medium','high','none')),
    status          TEXT NOT NULL CHECK (status IN ('pending_confirmation','isolated','repairing','pending_reinspect','recovered','scrapped')),
    title           TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    occurred_at     TIMESTAMPTZ NOT NULL,
    reported_at     TIMESTAMPTZ NOT NULL,
    confirmed_at    TIMESTAMPTZ,
    isolated_at     TIMESTAMPTZ,
    recovered_at    TIMESTAMPTZ,
    scrapped_at     TIMESTAMPTZ,
    idempotency_key TEXT NOT NULL UNIQUE,
    version         INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_incidents_kitchen ON incidents(kitchen_id);
CREATE INDEX IF NOT EXISTS idx_incidents_equipment ON incidents(equipment_id);
CREATE INDEX IF NOT EXISTS idx_incidents_status ON incidents(status);

CREATE TABLE IF NOT EXISTS incident_photos (
    id          TEXT PRIMARY KEY,
    incident_id TEXT NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    filename    TEXT NOT NULL,
    mime_type   TEXT NOT NULL DEFAULT '',
    stored_path TEXT NOT NULL,
    uploaded_by TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_photos_incident ON incident_photos(incident_id);

CREATE TABLE IF NOT EXISTS repairs (
    id           TEXT PRIMARY KEY,
    incident_id  TEXT NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    equipment_id TEXT NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
    started_at   TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,
    status       TEXT NOT NULL DEFAULT 'in_progress' CHECK (status IN ('in_progress','completed','cancelled')),
    version      INTEGER NOT NULL DEFAULT 1,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_repairs_incident ON repairs(incident_id);
CREATE INDEX IF NOT EXISTS idx_repairs_equipment ON repairs(equipment_id);

CREATE TABLE IF NOT EXISTS repair_steps (
    id            TEXT PRIMARY KEY,
    repair_id     TEXT NOT NULL REFERENCES repairs(id) ON DELETE CASCADE,
    order_index   INTEGER NOT NULL,
    operator_id   TEXT NOT NULL DEFAULT '',
    operator_name TEXT NOT NULL DEFAULT '',
    description   TEXT NOT NULL,
    duration_ns   BIGINT NOT NULL DEFAULT 0,
    performed_at  TIMESTAMPTZ NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_steps_repair ON repair_steps(repair_id);

CREATE TABLE IF NOT EXISTS part_consumption (
    id          TEXT PRIMARY KEY,
    repair_id   TEXT NOT NULL REFERENCES repairs(id) ON DELETE CASCADE,
    part_name   TEXT NOT NULL,
    quantity    INTEGER NOT NULL CHECK (quantity > 0),
    unit_price  NUMERIC(14,4) NOT NULL DEFAULT 0,
    currency    TEXT NOT NULL DEFAULT 'CNY',
    consumed_at TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_parts_repair ON part_consumption(repair_id);

CREATE TABLE IF NOT EXISTS external_service_records (
    id            TEXT PRIMARY KEY,
    repair_id     TEXT NOT NULL REFERENCES repairs(id) ON DELETE CASCADE,
    provider      TEXT NOT NULL,
    reference_code TEXT NOT NULL DEFAULT '',
    note          TEXT NOT NULL DEFAULT '',
    occurred_at   TIMESTAMPTZ NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_external_repair ON external_service_records(repair_id);

CREATE TABLE IF NOT EXISTS inspection_templates (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    items      JSONB NOT NULL DEFAULT '[]',
    thresholds JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS inspection_tasks (
    id           TEXT PRIMARY KEY,
    equipment_id TEXT NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
    kitchen_id   TEXT NOT NULL REFERENCES kitchens(id) ON DELETE CASCADE,
    team_id      TEXT,
    template_id  TEXT NOT NULL REFERENCES inspection_templates(id),
    scheduled_at TIMESTAMPTZ NOT NULL,
    due_at       TIMESTAMPTZ NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','in_progress','completed','overdue','skipped')),
    assignee_id  TEXT NOT NULL DEFAULT '',
    version      INTEGER NOT NULL DEFAULT 1,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_tasks_equipment ON inspection_tasks(equipment_id);
CREATE INDEX IF NOT EXISTS idx_tasks_status ON inspection_tasks(status);

CREATE TABLE IF NOT EXISTS inspection_results (
    id               TEXT PRIMARY KEY,
    task_id          TEXT NOT NULL REFERENCES inspection_tasks(id) ON DELETE CASCADE,
    equipment_id     TEXT NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
    inspected_at     TIMESTAMPTZ NOT NULL,
    inspector_id     TEXT NOT NULL DEFAULT '',
    inspector_name   TEXT NOT NULL DEFAULT '',
    values           JSONB NOT NULL DEFAULT '{}',
    booleans         JSONB NOT NULL DEFAULT '{}',
    notes            TEXT NOT NULL DEFAULT '',
    threshold_breach BOOLEAN NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_results_equipment ON inspection_results(equipment_id);

CREATE TABLE IF NOT EXISTS maintenance_plans (
    id           TEXT PRIMARY KEY,
    equipment_id TEXT NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
    name         TEXT NOT NULL,
    interval_ns  BIGINT NOT NULL,
    next_run_at  TIMESTAMPTZ NOT NULL,
    active       BOOLEAN NOT NULL DEFAULT TRUE,
    version      INTEGER NOT NULL DEFAULT 1,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS reinspection_evidence (
    id             TEXT PRIMARY KEY,
    incident_id    TEXT NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    equipment_id   TEXT NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
    inspector_id   TEXT NOT NULL DEFAULT '',
    inspector_name TEXT NOT NULL DEFAULT '',
    notes          TEXT NOT NULL DEFAULT '',
    photo_path     TEXT NOT NULL DEFAULT '',
    confirmed      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_evidence_incident ON reinspection_evidence(incident_id);

CREATE TABLE IF NOT EXISTS recovery_notifications (
    id           TEXT PRIMARY KEY,
    incident_id  TEXT NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    equipment_id TEXT NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
    kitchen_id   TEXT NOT NULL REFERENCES kitchens(id) ON DELETE CASCADE,
    channel      TEXT NOT NULL DEFAULT 'local_inbox',
    recipient    TEXT NOT NULL,
    subject      TEXT NOT NULL,
    body         TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','delivered','failed')),
    sent_at      TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_notify_incident ON recovery_notifications(incident_id);

CREATE TABLE IF NOT EXISTS suspension_periods (
    id           TEXT PRIMARY KEY,
    equipment_id TEXT NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
    incident_id  TEXT NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    started_at   TIMESTAMPTZ NOT NULL,
    ended_at     TIMESTAMPTZ,
    duration_ns  BIGINT NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_suspension_equipment ON suspension_periods(equipment_id);
CREATE INDEX IF NOT EXISTS idx_suspension_incident ON suspension_periods(incident_id);

CREATE TABLE IF NOT EXISTS alternative_equipment (
    id            TEXT PRIMARY KEY,
    incident_id   TEXT NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    original_id   TEXT NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
    substitute_id TEXT NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
    notes         TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS activity_impacts (
    id           TEXT PRIMARY KEY,
    incident_id  TEXT NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    activity_name TEXT NOT NULL,
    impact_type  TEXT NOT NULL CHECK (impact_type IN ('suspended','delayed','cancelled','replaced')),
    description  TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_impacts_incident ON activity_impacts(incident_id);

CREATE TABLE IF NOT EXISTS audit_log (
    id          TEXT PRIMARY KEY,
    actor_id    TEXT NOT NULL DEFAULT '',
    actor_name  TEXT NOT NULL DEFAULT '',
    actor_role  TEXT NOT NULL DEFAULT '',
    action      TEXT NOT NULL,
    resource    TEXT NOT NULL,
    resource_id TEXT NOT NULL DEFAULT '',
    kitchen_id  TEXT NOT NULL DEFAULT '',
    before      TEXT NOT NULL DEFAULT '',
    after       TEXT NOT NULL DEFAULT '',
    occurred_at TIMESTAMPTZ NOT NULL,
    request_id  TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_audit_resource ON audit_log(resource, resource_id);
CREATE INDEX IF NOT EXISTS idx_audit_actor ON audit_log(actor_id);

CREATE TABLE IF NOT EXISTS alerts (
    id          TEXT PRIMARY KEY,
    type        TEXT NOT NULL,
    severity    TEXT NOT NULL CHECK (severity IN ('info','warning','critical')),
    resource    TEXT NOT NULL,
    resource_id TEXT NOT NULL DEFAULT '',
    kitchen_id  TEXT NOT NULL DEFAULT '',
    assigned_to TEXT NOT NULL DEFAULT '',
    message     TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open','acknowledged','resolved')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_alerts_assignee ON alerts(assigned_to);
CREATE INDEX IF NOT EXISTS idx_alerts_status ON alerts(status);

CREATE TABLE IF NOT EXISTS incident_timeline (
    id          TEXT PRIMARY KEY,
    incident_id TEXT NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    occurred_at TIMESTAMPTZ NOT NULL,
    event_type  TEXT NOT NULL,
    actor_id    TEXT NOT NULL DEFAULT '',
    actor_name  TEXT NOT NULL DEFAULT '',
    summary     TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_timeline_incident ON incident_timeline(incident_id);

CREATE TABLE IF NOT EXISTS equipment_profiles (
    id              TEXT PRIMARY KEY,
    equipment_id    TEXT NOT NULL UNIQUE REFERENCES equipment(id) ON DELETE CASCADE,
    manufacturer    TEXT NOT NULL DEFAULT '',
    model_number    TEXT NOT NULL DEFAULT '',
    purchase_date   TIMESTAMPTZ,
    purchase_price  NUMERIC(14,4) NOT NULL DEFAULT 0,
    currency        TEXT NOT NULL DEFAULT 'CNY',
    warranty_expiry TIMESTAMPTZ,
    metadata        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
