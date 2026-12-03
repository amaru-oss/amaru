-- +goose Up
-- The Work Item an Execution was started for (ULID; '' when none). It keys the Worktree of the
-- Execution's agent Steps (ADR-0082 decision 4). Set when the Execution is created; Commit never
-- updates it, and the trigger refuses an update that tries.
ALTER TABLE executions
    ADD COLUMN work_item_id text NOT NULL DEFAULT '';

-- +goose StatementBegin
CREATE FUNCTION executions_work_item_is_immutable() RETURNS trigger AS $$
BEGIN
    IF NEW.work_item_id IS DISTINCT FROM OLD.work_item_id THEN
        RAISE EXCEPTION 'execution % work item is fixed and cannot change', OLD.id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER executions_work_item_immutable BEFORE UPDATE ON executions
    FOR EACH ROW EXECUTE FUNCTION executions_work_item_is_immutable();
