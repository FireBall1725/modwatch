-- SPDX-License-Identifier: AGPL-3.0-only
-- Copyright (C) 2026 FireBall1725

-- The points balance CurseForge itself reported when the rewards file was exported, to check the ledger against.
-- One row, id 1; an import only replaces it with a newer reading.
CREATE TABLE reward_balance (
    id          INTEGER PRIMARY KEY,
    points      DOUBLE PRECISION NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL
);
