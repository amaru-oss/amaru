-- +goose Up
-- ADR-0074 §3: the Platform-recorded revision index of Project Workflows. The working-tree file
-- at .amaru/workflows/<id>.yaml is the definition; these rows are append-only history.
CREATE TABLE workflow_revisions (
    project_key text        NOT NULL CHECK (project_key <> ''),
    workflow_id text        NOT NULL CHECK (workflow_id ~ '^[a-z][a-z0-9-]{1,62}[a-z0-9]$'),
    revision    integer     NOT NULL CHECK (revision >= 1),
    hash        text        NOT NULL CHECK (hash ~ '^[0-9a-f]{64}$'),
    deleted     boolean     NOT NULL DEFAULT false,
    recorded_at timestamptz NOT NULL,
    created_at  timestamptz NOT NULL,
    definition  jsonb       NOT NULL CHECK (jsonb_typeof(definition) = 'object'),
    PRIMARY KEY (project_key, workflow_id, revision)
);

-- +goose StatementBegin
CREATE FUNCTION workflow_revisions_are_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'workflow revisions are append-only';
END $$;
-- +goose StatementEnd

CREATE TRIGGER workflow_revisions_immutable BEFORE UPDATE OR DELETE ON workflow_revisions
    FOR EACH ROW EXECUTE FUNCTION workflow_revisions_are_immutable();
