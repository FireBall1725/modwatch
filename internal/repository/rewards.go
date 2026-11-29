// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

package repository

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"sort"
	"time"

	"github.com/fireball1725/modwatch/internal/models"
)

// rewardEpsilon is how far apart two stored point values must be to count as a change.
const rewardEpsilon = 1e-6

// summaryMonths is how many months of earnings the summary keeps.
const summaryMonths = 24

func sameFloat(a, b float64) bool { return math.Abs(a-b) < rewardEpsilon }

func sameUnitPrice(a, b *float64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return sameFloat(*a, *b)
}

// sameReward says whether a stored transaction already holds everything the imported one says.
func sameReward(a, b models.RewardTransaction) bool {
	if !a.At.Truncate(time.Millisecond).Equal(b.At.Truncate(time.Millisecond)) || a.TypeCode != b.TypeCode || a.Type != b.Type ||
		a.Status != b.Status || a.OrderID != b.OrderID || a.Item != b.Item || a.Quantity != b.Quantity ||
		!sameFloat(a.PointsChange, b.PointsChange) || !sameUnitPrice(a.UnitPrice, b.UnitPrice) || len(a.Projects) != len(b.Projects) {
		return false
	}
	have := map[string]models.RewardProject{}
	for _, p := range a.Projects {
		have[p.Slug] = p
	}
	for _, p := range b.Projects {
		h, ok := have[p.Slug]
		if !ok || h.Name != p.Name || !sameFloat(h.Points, p.Points) {
			return false
		}
	}
	return true
}

func (r *Repo) storedRewards(ctx context.Context, tx *sql.Tx) (map[int64]models.RewardTransaction, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, occurred_at, type_code, type, status, points_change, order_id, item, quantity, unit_price FROM reward_transactions`)
	if err != nil {
		return nil, err
	}
	out := map[int64]models.RewardTransaction{}
	for rows.Next() {
		var t models.RewardTransaction
		var at time.Time
		var order sql.NullInt64
		var price sql.NullFloat64
		if err := rows.Scan(&t.ID, &at, &t.TypeCode, &t.Type, &t.Status, &t.PointsChange, &order, &t.Item, &t.Quantity, &price); err != nil {
			_ = rows.Close()
			return nil, err
		}
		t.At = at.UTC()
		t.OrderID = order.Int64
		if price.Valid {
			p := price.Float64
			t.UnitPrice = &p
		}
		out[t.ID] = t
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	prows, err := tx.QueryContext(ctx, `SELECT transaction_id, project_slug, project_name, points FROM reward_transaction_projects`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = prows.Close() }()
	for prows.Next() {
		var id int64
		var p models.RewardProject
		if err := prows.Scan(&id, &p.Slug, &p.Name, &p.Points); err != nil {
			return nil, err
		}
		if t, ok := out[id]; ok {
			t.Projects = append(t.Projects, p)
			out[id] = t
		}
	}
	return out, prows.Err()
}

func writeReward(ctx context.Context, tx *sql.Tx, t models.RewardTransaction, exists bool, now time.Time) error {
	var order any
	if t.OrderID != 0 {
		order = t.OrderID
	}
	var price any
	if t.UnitPrice != nil {
		price = *t.UnitPrice
	}
	if exists {
		if _, err := tx.ExecContext(ctx, `
			UPDATE reward_transactions SET occurred_at = $2, type_code = $3, type = $4, status = $5, points_change = $6,
				order_id = $7, item = $8, quantity = $9, unit_price = $10, updated_at = $11
			WHERE id = $1`,
			t.ID, tz(t.At), t.TypeCode, t.Type, t.Status, t.PointsChange, order, t.Item, t.Quantity, price, tz(now)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM reward_transaction_projects WHERE transaction_id = $1`, t.ID); err != nil {
			return err
		}
	} else if _, err := tx.ExecContext(ctx, `
		INSERT INTO reward_transactions (id, occurred_at, type_code, type, status, points_change, order_id, item, quantity, unit_price, imported_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $11)`,
		t.ID, tz(t.At), t.TypeCode, t.Type, t.Status, t.PointsChange, order, t.Item, t.Quantity, price, tz(now)); err != nil {
		return err
	}
	for _, p := range t.Projects {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO reward_transaction_projects (transaction_id, project_slug, project_name, points) VALUES ($1, $2, $3, $4)`,
			t.ID, p.Slug, p.Name, p.Points); err != nil {
			return err
		}
	}
	return nil
}

// ImportRewards stores the transactions in one go. A transaction is matched by CurseForge's id: a new one is added,
// one that differs from what is stored is updated, and one that matches is left alone. Nothing is ever removed, so
// an older or shorter file can't take data away.
func (r *Repo) ImportRewards(ctx context.Context, txs []models.RewardTransaction, balance *models.RewardBalance, now time.Time) (models.RewardImport, error) {
	var res models.RewardImport
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer func() { _ = tx.Rollback() }()

	stored, err := r.storedRewards(ctx, tx)
	if err != nil {
		return res, err
	}
	for _, t := range txs {
		have, exists := stored[t.ID]
		if exists && sameReward(have, t) {
			res.Unchanged++
			continue
		}
		if err := writeReward(ctx, tx, t, exists, now); err != nil {
			return res, err
		}
		stored[t.ID] = t
		if exists {
			res.Updated++
		} else {
			res.Added++
		}
	}
	if balance != nil {
		if res.BalanceUpdated, err = saveRewardBalance(ctx, tx, *balance); err != nil {
			return res, err
		}
	}
	return res, tx.Commit()
}

// saveRewardBalance keeps the newest balance reading. An older reading never replaces a newer one; a newer reading
// with the same points only moves the time it was taken. It reports whether the points changed.
func saveRewardBalance(ctx context.Context, tx *sql.Tx, b models.RewardBalance) (bool, error) {
	var points float64
	var at time.Time
	err := tx.QueryRowContext(ctx, `SELECT points, recorded_at FROM reward_balance WHERE id = 1`).Scan(&points, &at)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = tx.ExecContext(ctx, `INSERT INTO reward_balance (id, points, recorded_at) VALUES (1, $1, $2)`, b.Points, tz(b.RecordedAt))
		return true, err
	}
	if err != nil {
		return false, err
	}
	if !b.RecordedAt.After(at.UTC()) {
		return false, nil
	}
	_, err = tx.ExecContext(ctx, `UPDATE reward_balance SET points = $1, recorded_at = $2 WHERE id = 1`, b.Points, tz(b.RecordedAt))
	return !sameFloat(points, b.Points), err
}

func isEarning(code int) bool {
	return code == models.RewardPoints || code == models.RewardServerPoints
}

func isOrder(code int) bool {
	return code == models.RewardPlaced || code == models.RewardFulfilled || code == models.RewardAccounting
}

// RewardSummary boils the stored ledger down. It returns a zero summary, with empty lists, when nothing was imported.
func (r *Repo) RewardSummary(ctx context.Context, now time.Time) (models.RewardSummary, error) {
	s := models.RewardSummary{Months: []models.RewardMonth{}, Projects: []models.RewardProjectTotal{}, Orders: []models.RewardOrder{}, Expiries: []models.RewardExpiry{}}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, occurred_at, type_code, status, points_change, order_id, item, quantity, unit_price, updated_at FROM reward_transactions`)
	if err != nil {
		return s, err
	}
	monthly := map[string]float64{}
	orders := map[int64]*models.RewardOrder{}
	for rows.Next() {
		var id int64
		var at, updated time.Time
		var code, qty int
		var status, item string
		var change float64
		var order sql.NullInt64
		var price sql.NullFloat64
		if err := rows.Scan(&id, &at, &code, &status, &change, &order, &item, &qty, &price, &updated); err != nil {
			_ = rows.Close()
			return s, err
		}
		at, updated = at.UTC(), updated.UTC()
		s.Transactions++
		if s.FirstAt.IsZero() || at.Before(s.FirstAt) {
			s.FirstAt = at
		}
		if at.After(s.LastAt) {
			s.LastAt = at
		}
		if updated.After(s.ChangedAt) {
			s.ChangedAt = updated
		}
		switch {
		case isEarning(code):
			s.Earned += change
			monthly[at.Format("2006-01")] += change
		case code == models.RewardExpired:
			s.Expired += math.Abs(change)
			s.Expiries = append(s.Expiries, models.RewardExpiry{At: at, Points: math.Abs(change)})
		case code == models.RewardTransferred:
			s.Transferred += math.Abs(change)
		case isOrder(code) && order.Valid:
			// An order has a line per status; the earliest says when it was placed and the latest how it stands.
			o := orders[order.Int64]
			if o == nil {
				o = &models.RewardOrder{ID: order.Int64, Item: item, Quantity: qty, Points: change * float64(qty), PlacedAt: at, UpdatedAt: at, Status: status}
				if price.Valid {
					v := math.Round(price.Float64*float64(qty)*100) / 100
					o.Value = &v
				}
				orders[order.Int64] = o
				continue
			}
			if at.Before(o.PlacedAt) {
				o.PlacedAt = at
			}
			if at.After(o.UpdatedAt) {
				o.UpdatedAt, o.Status = at, status
			}
		}
	}
	if err := rows.Close(); err != nil {
		return s, err
	}
	if err := rows.Err(); err != nil {
		return s, err
	}

	sort.Slice(s.Expiries, func(i, j int) bool { return s.Expiries[i].At.After(s.Expiries[j].At) })
	for _, o := range orders {
		s.Spent += o.Points
		if o.Value != nil {
			s.RedeemedValue += *o.Value
		}
		s.Orders = append(s.Orders, *o)
	}
	sort.Slice(s.Orders, func(i, j int) bool { return s.Orders[i].PlacedAt.After(s.Orders[j].PlacedAt) })
	s.Balance = s.Earned - s.Expired - s.Transferred - s.Spent

	months := make([]string, 0, len(monthly))
	for m := range monthly {
		months = append(months, m)
	}
	sort.Strings(months)
	if len(months) > summaryMonths {
		months = months[len(months)-summaryMonths:]
	}
	for _, m := range months {
		s.Months = append(s.Months, models.RewardMonth{Month: m, Points: monthly[m]})
	}

	prows, err := r.db.QueryContext(ctx, `
		SELECT p.project_slug, p.project_name, p.points, t.occurred_at
		FROM reward_transaction_projects p JOIN reward_transactions t ON t.id = p.transaction_id`)
	if err != nil {
		return s, err
	}
	defer func() { _ = prows.Close() }()
	totals := map[string]*models.RewardProjectTotal{}
	since := now.Add(-30 * 24 * time.Hour)
	for prows.Next() {
		var slug, name string
		var points float64
		var at time.Time
		if err := prows.Scan(&slug, &name, &points, &at); err != nil {
			return s, err
		}
		p := totals[slug]
		if p == nil {
			p = &models.RewardProjectTotal{Slug: slug, Name: name}
			totals[slug] = p
		}
		p.Points += points
		if at.After(since) {
			p.Last30Days += points
		}
	}
	if err := prows.Err(); err != nil {
		return s, err
	}
	for _, p := range totals {
		s.Projects = append(s.Projects, *p)
	}
	var rp float64
	var rat time.Time
	switch err := r.db.QueryRowContext(ctx, `SELECT points, recorded_at FROM reward_balance WHERE id = 1`).Scan(&rp, &rat); {
	case err == nil:
		s.Reported = &models.RewardBalance{Points: rp, RecordedAt: rat.UTC()}
	case !errors.Is(err, sql.ErrNoRows):
		return s, err
	}
	sort.Slice(s.Projects, func(i, j int) bool {
		if s.Projects[i].Points != s.Projects[j].Points {
			return s.Projects[i].Points > s.Projects[j].Points
		}
		return s.Projects[i].Name < s.Projects[j].Name
	})
	return s, nil
}
