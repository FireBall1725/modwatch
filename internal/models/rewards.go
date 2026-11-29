// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

package models

import "time"

// The transaction types CurseForge numbers in its rewards ledger.
const (
	RewardPoints       = 1  // a day's download points
	RewardTransferred  = 2  // points moved to another user
	RewardPlaced       = 5  // an order was placed
	RewardExpired      = 7  // points expired
	RewardFulfilled    = 8  // an order was fulfilled
	RewardAccounting   = 11 // an order was sent to accounting
	RewardServerPoints = 13 // a day's server points
)

// RewardProject is what one project earned in a points transaction.
type RewardProject struct {
	Slug   string
	Name   string
	Points float64
}

// RewardTransaction is one line of the CurseForge rewards ledger. On an order, PointsChange is the points per unit.
type RewardTransaction struct {
	ID           int64
	At           time.Time
	TypeCode     int
	Type         string
	Status       string
	PointsChange float64
	OrderID      int64 // 0 when the transaction is not an order
	Item         string
	Quantity     int
	UnitPrice    *float64
	Projects     []RewardProject
}

// RewardBalance is the points balance CurseForge reported at RecordedAt.
type RewardBalance struct {
	Points     float64
	RecordedAt time.Time
}

// RewardImport counts what an import did with the transactions in the file, and whether it moved the stored balance.
type RewardImport struct {
	Added          int
	Updated        int
	Unchanged      int
	BalanceUpdated bool
}

// RewardMonth is the points earned in one UTC month, such as 2026-11.
type RewardMonth struct {
	Month  string
	Points float64
}

// RewardExpiry is points that ran out on a date.
type RewardExpiry struct {
	At     time.Time
	Points float64
}

// RewardProjectTotal is what one project earned: over the whole ledger, and in the last 30 days.
type RewardProjectTotal struct {
	Slug       string
	Name       string
	Points     float64
	Last30Days float64
}

// RewardOrder is a redeem, counted once however many status lines it has.
type RewardOrder struct {
	ID        int64
	Item      string
	Quantity  int
	Points    float64
	Value     *float64
	Status    string
	PlacedAt  time.Time
	UpdatedAt time.Time
}

// RewardSummary is the imported ledger boiled down. Balance is what the ledger adds up to, not what CurseForge shows.
type RewardSummary struct {
	Transactions  int
	FirstAt       time.Time
	LastAt        time.Time
	ChangedAt     time.Time
	Earned        float64
	Expired       float64
	Transferred   float64
	Spent         float64
	RedeemedValue float64
	Balance       float64
	// Reported is the balance CurseForge itself gave, or nil when no file carried one.
	Reported *RewardBalance
	// Expiries lists each expiry, newest first.
	Expiries []RewardExpiry
	Months   []RewardMonth
	Projects []RewardProjectTotal
	Orders   []RewardOrder
}
