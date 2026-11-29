-- SPDX-License-Identifier: AGPL-3.0-only
-- Copyright (C) 2026 FireBall1725

-- The CurseForge rewards ledger, imported from a file the browser extension exports. CurseForge's API has no
-- revenue, so this is the only source. id is CurseForge's own transaction id, which makes an import repeatable.
CREATE TABLE reward_transactions (
    id            BIGINT PRIMARY KEY,
    occurred_at   TIMESTAMPTZ NOT NULL,
    type_code     INTEGER NOT NULL,
    type          TEXT NOT NULL,
    status        TEXT NOT NULL DEFAULT '',
    points_change DOUBLE PRECISION NOT NULL,
    order_id      BIGINT,
    item          TEXT NOT NULL DEFAULT '',
    quantity      INTEGER NOT NULL DEFAULT 0,
    unit_price    DOUBLE PRECISION,
    imported_at   TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL
);

CREATE INDEX reward_transactions_occurred_at ON reward_transactions (occurred_at);

-- What each project earned in a points transaction.
CREATE TABLE reward_transaction_projects (
    transaction_id BIGINT NOT NULL REFERENCES reward_transactions (id) ON DELETE CASCADE,
    project_slug   TEXT NOT NULL,
    project_name   TEXT NOT NULL,
    points         DOUBLE PRECISION NOT NULL,
    PRIMARY KEY (transaction_id, project_slug)
);
