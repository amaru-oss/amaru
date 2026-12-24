-- +goose Up
-- ADR-0077 item 2: a Grant records why the human made it, and the reason never changes. There is
-- no default: before v1.0 nothing is backfilled, so a database that already holds Grants must be
-- recreated (AGENTS.md rule 10).
ALTER TABLE grants ADD COLUMN reason text NOT NULL CHECK (btrim(reason) <> '');

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION grants_are_append_only() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'grant % cannot be deleted; revoke it', OLD.id;
    END IF;
    IF NEW.id IS DISTINCT FROM OLD.id OR NEW.level IS DISTINCT FROM OLD.level
       OR NEW.project_id IS DISTINCT FROM OLD.project_id OR NEW.subject_kind IS DISTINCT FROM OLD.subject_kind
       OR NEW.subject_id IS DISTINCT FROM OLD.subject_id OR NEW.capabilities IS DISTINCT FROM OLD.capabilities
       OR NEW.resource_type IS DISTINCT FROM OLD.resource_type OR NEW.resource_value IS DISTINCT FROM OLD.resource_value
       OR NEW.definition_hash IS DISTINCT FROM OLD.definition_hash OR NEW.granted_by IS DISTINCT FROM OLD.granted_by
       OR NEW.created_at IS DISTINCT FROM OLD.created_at OR NEW.expires_at IS DISTINCT FROM OLD.expires_at
       OR NEW.reason IS DISTINCT FROM OLD.reason THEN
        RAISE EXCEPTION 'grant % cannot be edited; revoke it and make a new one', OLD.id;
    END IF;
    IF OLD.status <> 'active' AND NEW.status IS DISTINCT FROM OLD.status THEN
        RAISE EXCEPTION 'grant % is % and cannot change status', OLD.id, OLD.status;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
