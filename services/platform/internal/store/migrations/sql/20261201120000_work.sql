-- +goose Up
-- ADR-0070: Work Packages and Work Items, owned by the Project that created them. Command
-- outcomes go to commands, change Events to project_events, in the same transaction.

-- The Instance counter behind display prefixes (ADR-0070 §2): P followed by the counter in
-- base 36, at most nine digits. It never wraps and a committed value is never reused.
CREATE TABLE work_prefix_counter (
    one  boolean PRIMARY KEY DEFAULT true CHECK (one),
    last bigint  NOT NULL CHECK (last BETWEEN 0 AND 101559956668415)
);
INSERT INTO work_prefix_counter (one, last) VALUES (true, 0);

-- One row per Project with Work. Its row lock serializes the Project's Work writes (ADR-0070
-- §1, §5). The prefix is reserved when the Project creates its first Item.
CREATE TABLE work_projects (
    project_key text    PRIMARY KEY CHECK (project_key <> ''),
    prefix      text    UNIQUE CHECK (prefix ~ '^P[0-9A-Z]{1,9}$'),
    last_item   integer NOT NULL DEFAULT 0 CHECK (last_item BETWEEN 0 AND 999999999),
    CHECK (prefix IS NOT NULL OR last_item = 0)
);

CREATE TABLE work_packages (
    project_key text        NOT NULL REFERENCES work_projects(project_key),
    id          text        PRIMARY KEY CHECK (id ~ '^[0-9A-HJKMNP-TV-Z]{26}$'),
    title       text        NOT NULL CHECK (title <> ''),
    summary     text        NOT NULL,
    status      text        NOT NULL CHECK (status IN ('planned', 'active', 'completed', 'cancelled')),
    version     integer     NOT NULL CHECK (version >= 1),
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL,
    UNIQUE (project_key, id)
);

-- An Item belongs to a Package of its own Project; the composite key enforces it.
CREATE TABLE work_items (
    project_key    text        NOT NULL,
    id             text        PRIMARY KEY CHECK (id ~ '^[0-9A-HJKMNP-TV-Z]{26}$'),
    package_id     text        NOT NULL,
    number         integer     NOT NULL CHECK (number BETWEEN 1 AND 999999999),
    key            text        NOT NULL UNIQUE CHECK (key ~ '^P[0-9A-Z]{1,9}-[1-9][0-9]{0,8}$'),
    title          text        NOT NULL CHECK (title <> ''),
    intent         text        NOT NULL,
    status         text        NOT NULL CHECK (status IN ('todo', 'in_progress', 'blocked', 'done')),
    blocked_reason text        NOT NULL DEFAULT '' CHECK (status = 'blocked' OR blocked_reason = ''),
    owner_label    text        NOT NULL DEFAULT '',
    workflow_id    text        NOT NULL DEFAULT '',
    depends_on     jsonb       NOT NULL DEFAULT '[]' CHECK (CASE WHEN jsonb_typeof(depends_on) = 'array' THEN jsonb_array_length(depends_on) <= 20 ELSE false END),
    version        integer     NOT NULL CHECK (version >= 1),
    created_at     timestamptz NOT NULL,
    updated_at     timestamptz NOT NULL,
    UNIQUE (project_key, number),
    FOREIGN KEY (project_key, package_id) REFERENCES work_packages(project_key, id)
);
CREATE INDEX work_items_project ON work_items (project_key, id);

-- The change Event CHECK of project_events already admits work.package.changed and
-- work.item.changed (20261130120000_project_change_events.sql).
