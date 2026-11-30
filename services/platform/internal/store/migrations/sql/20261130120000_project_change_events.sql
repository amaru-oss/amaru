-- +goose Up
-- ADR-0074: Work, Workflow and Agent changes share the Project cursor with Execution Events.
-- A row is either an Execution Event reference or a typed change; the composite foreign key
-- is not checked while its columns are NULL.
ALTER TABLE project_events
    ALTER COLUMN execution_id DROP NOT NULL,
    ALTER COLUMN execution_seq DROP NOT NULL,
    ADD COLUMN type text,
    ADD COLUMN resource_type text,
    ADD COLUMN resource_id text,
    ADD COLUMN correlation_id text,
    ADD COLUMN occurred_at timestamptz,
    ADD COLUMN data jsonb,
    ADD CONSTRAINT project_events_one_form CHECK (
        (execution_id IS NOT NULL AND execution_seq IS NOT NULL
            AND type IS NULL AND resource_type IS NULL AND resource_id IS NULL
            AND correlation_id IS NULL AND occurred_at IS NULL AND data IS NULL)
        OR (execution_id IS NULL AND execution_seq IS NULL
            AND type IN ('work.package.changed', 'work.item.changed', 'agent.changed', 'workflow.changed')
            AND resource_type <> '' AND resource_id <> '' AND occurred_at IS NOT NULL
            AND jsonb_typeof(data) = 'object'
            AND (correlation_id IS NULL OR char_length(correlation_id) BETWEEN 1 AND 200))
    );
