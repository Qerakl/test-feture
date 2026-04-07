CREATE TABLE IF NOT EXISTS recurrence_rules (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	default_status TEXT NOT NULL,
	kind TEXT NOT NULL,
	config JSONB NOT NULL DEFAULT '{}'::jsonb,
	anchor_at TIMESTAMPTZ NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_recurrence_rules_kind ON recurrence_rules (kind);

ALTER TABLE tasks
	ADD COLUMN IF NOT EXISTS scheduled_at TIMESTAMPTZ,
	ADD COLUMN IF NOT EXISTS recurrence_rule_id BIGINT REFERENCES recurrence_rules (id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_tasks_recurrence_rule_id ON tasks (recurrence_rule_id);
CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_at ON tasks (scheduled_at);

CREATE UNIQUE INDEX IF NOT EXISTS idx_tasks_rule_scheduled_unique
	ON tasks (recurrence_rule_id, scheduled_at)
	WHERE recurrence_rule_id IS NOT NULL;
