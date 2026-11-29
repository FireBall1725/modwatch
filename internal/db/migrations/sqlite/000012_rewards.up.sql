-- SPDX-License-Identifier: AGPL-3.0-only
-- Copyright (C) 2026 FireBall1725

-- The CurseForge rewards ledger, imported from a file the browser extension exports. CurseForge's API has no
-- revenue, so this is the only source. id is CurseForge's own transaction id, which makes an import repeatable.
CREATE TABLE reward_transactions (
    id            INTEGER PRIMARY KEY,
    occurred_at   DATETIME NOT NULL,
    type_code     INTEGER NOT NULL,
    type          TEXT NOT NULL,
    status        TEXT NOT NULL DEFAULT '',
    points_change REAL NOT NULL,
    order_id      INTEGER,
    item          TEXT NOT NULL DEFAULT '',
    quantity      INTEGER NOT NULL DEFAULT 0,
    unit_price    REAL,
    imported_at   DATETIME NOT NULL,
    updated_at    DATETIME NOT NULL
);

CREATE INDEX reward_transactions_occurred_at ON reward_transactions (occurred_at);

-- What each project earned in a points transaction.
CREATE TABLE reward_transaction_projects (
    transaction_id INTEGER NOT NULL REFERENCES reward_transactions (id) ON DELETE CASCADE,
    project_slug   TEXT NOT NULL,
    project_name   TEXT NOT NULL,
    points         REAL NOT NULL,
    PRIMARY KEY (transaction_id, project_slug)
);
