-- +goose Up
-- ADR-0074 §3: the Platform-recorded revision index of Project Agents. The working-tree file at
-- .amaru/agents/<id>.yaml is the definition; these rows are append-only history.
CREATE TABLE agent_revisions (
    project_key text        NOT NULL CHECK (project_key <> ''),
    agent_id    text        NOT NULL CHECK (agent_id ~ '^[a-z][a-z0-9-]{1,62}[a-z0-9]$'),
    revision    integer     NOT NULL CHECK (revision >= 1),
    hash        text        NOT NULL CHECK (hash ~ '^[0-9a-f]{64}$'),
    deleted     boolean     NOT NULL DEFAULT false,
    recorded_at timestamptz NOT NULL,
    definition  jsonb       NOT NULL CHECK (jsonb_typeof(definition) = 'object'),
    PRIMARY KEY (project_key, agent_id, revision)
);

-- +goose StatementBegin
CREATE FUNCTION agent_revisions_are_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'agent revisions are append-only';
END $$;
-- +goose StatementEnd

CREATE TRIGGER agent_revisions_immutable BEFORE UPDATE OR DELETE ON agent_revisions
    FOR EACH ROW EXECUTE FUNCTION agent_revisions_are_immutable();
