// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

package repository

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/fireball1725/modwatch/internal/models"
)

var rewardNow = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

func pointsDay(id int64, day int, code int, projects ...models.RewardProject) models.RewardTransaction {
	var sum float64
	for _, p := range projects {
		sum += p.Points
	}
	return models.RewardTransaction{
		ID: id, At: time.Date(2026, 11, day, 5, 21, 13, 0, time.UTC), TypeCode: code, Type: "Points generated",
		PointsChange: sum, Projects: projects,
	}
}

func order(id int64, code int, status string, at time.Time) models.RewardTransaction {
	price := 0.05
	return models.RewardTransaction{
		ID: id, At: at, TypeCode: code, Type: "Order", Status: status, PointsChange: 1,
		OrderID: 23962, Item: "$0.05 Employee Reimbursement", Quantity: 5833, UnitPrice: &price,
	}
}

func rewardProj(slug string, points float64) models.RewardProject {
	return models.RewardProject{Slug: slug, Name: slug, Points: points}
}

func TestImportRewardsAddsThenLeavesAnIdenticalFileAlone(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	file := []models.RewardTransaction{pointsDay(1, 28, models.RewardPoints, rewardProj("a", 2), rewardProj("b", 1)), pointsDay(2, 29, models.RewardPoints, rewardProj("a", 3))}

	got, err := r.ImportRewards(ctx, file, nil, rewardNow)
	if err != nil || got != (models.RewardImport{Added: 2}) {
		t.Fatalf("first import = %+v, %v; want 2 added", got, err)
	}
	got, err = r.ImportRewards(ctx, file, nil, rewardNow.Add(time.Hour))
	if err != nil || got != (models.RewardImport{Unchanged: 2}) {
		t.Fatalf("second import = %+v, %v; want 2 unchanged", got, err)
	}
	s, err := r.RewardSummary(ctx, rewardNow)
	if err != nil {
		t.Fatal(err)
	}
	if s.Transactions != 2 || !s.ChangedAt.Equal(rewardNow) {
		t.Errorf("an unchanged import must not move the change time: %+v", s)
	}
}

func TestImportRewardsUpdatesOnlyWhatChanged(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	base := []models.RewardTransaction{pointsDay(1, 28, models.RewardPoints, rewardProj("a", 2)), pointsDay(2, 29, models.RewardPoints, rewardProj("a", 3))}
	if _, err := r.ImportRewards(ctx, base, nil, rewardNow); err != nil {
		t.Fatal(err)
	}

	changed := []models.RewardTransaction{pointsDay(1, 28, models.RewardPoints, rewardProj("a", 2)), pointsDay(2, 29, models.RewardPoints, rewardProj("a", 3.5), rewardProj("c", 1))}
	got, err := r.ImportRewards(ctx, changed, nil, rewardNow.Add(time.Hour))
	if err != nil || got != (models.RewardImport{Updated: 1, Unchanged: 1}) {
		t.Fatalf("import = %+v, %v; want 1 updated and 1 unchanged", got, err)
	}
	s, _ := r.RewardSummary(ctx, rewardNow)
	if len(s.Projects) != 2 || math.Abs(s.Projects[0].Points-5.5) > 1e-9 {
		t.Errorf("projects after the update = %+v", s.Projects)
	}
}

func TestImportRewardsNeverRemovesWhatTheFileLeavesOut(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	if _, err := r.ImportRewards(ctx, []models.RewardTransaction{pointsDay(1, 28, models.RewardPoints, rewardProj("a", 2)), pointsDay(2, 29, models.RewardPoints, rewardProj("a", 3))}, nil, rewardNow); err != nil {
		t.Fatal(err)
	}
	got, err := r.ImportRewards(ctx, []models.RewardTransaction{pointsDay(2, 29, models.RewardPoints, rewardProj("a", 3))}, nil, rewardNow)
	if err != nil || got.Unchanged != 1 || got.Added != 0 {
		t.Fatalf("import = %+v, %v", got, err)
	}
	if s, _ := r.RewardSummary(ctx, rewardNow); s.Transactions != 2 {
		t.Errorf("transactions = %d, want 2: a shorter file must not delete", s.Transactions)
	}
}

func TestImportRewardsHandlesARepeatedIDInOneFile(t *testing.T) {
	r := newRepo(t)
	one := pointsDay(1, 28, models.RewardPoints, rewardProj("a", 2))
	got, err := r.ImportRewards(context.Background(), []models.RewardTransaction{one, one}, nil, rewardNow)
	if err != nil || got != (models.RewardImport{Added: 1, Unchanged: 1}) {
		t.Fatalf("import = %+v, %v", got, err)
	}
}

func TestRewardSummaryCountsAnOrderOnceAndBalances(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	apr := func(d int) time.Time { return time.Date(2016, 4, d, 0, 0, 0, 0, time.UTC) }
	file := []models.RewardTransaction{
		pointsDay(1, 28, models.RewardPoints, rewardProj("a", 10000)),
		pointsDay(2, 29, models.RewardServerPoints, rewardProj("a", 0.5)),
		order(10, models.RewardPlaced, "Placed", apr(9)),
		order(11, models.RewardFulfilled, "Fulfilled", apr(12)),
		{ID: 12, At: apr(1), TypeCode: models.RewardExpired, Type: "Points expired", PointsChange: -20},
		{ID: 13, At: apr(2), TypeCode: models.RewardTransferred, Type: "Transferred to user", PointsChange: -100},
	}
	if _, err := r.ImportRewards(ctx, file, nil, rewardNow); err != nil {
		t.Fatal(err)
	}
	s, err := r.RewardSummary(ctx, rewardNow)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Orders) != 1 || s.Orders[0].Points != 5833 || s.Orders[0].Status != "Fulfilled" || !s.Orders[0].PlacedAt.Equal(apr(9)) {
		t.Fatalf("orders = %+v, want one order of 5833 points, placed on the 9th and now Fulfilled", s.Orders)
	}
	if s.Orders[0].Value == nil || math.Abs(*s.Orders[0].Value-291.65) > 1e-9 {
		t.Errorf("order value = %v, want 291.65", s.Orders[0].Value)
	}
	if len(s.Expiries) != 1 || s.Expiries[0].Points != 20 || !s.Expiries[0].At.Equal(apr(1)) {
		t.Errorf("expiries = %+v, want one of 20 points on the 1st", s.Expiries)
	}
	if s.Earned != 10000.5 || s.Expired != 20 || s.Transferred != 100 || s.Spent != 5833 {
		t.Errorf("totals = %+v", s)
	}
	if want := 10000.5 - 20 - 100 - 5833; math.Abs(s.Balance-want) > 1e-9 {
		t.Errorf("balance = %v, want %v", s.Balance, want)
	}
	if len(s.Months) != 1 || s.Months[0].Month != "2026-11" {
		t.Errorf("months = %+v", s.Months)
	}
}

func TestRewardSummaryOfNothingHasEmptyLists(t *testing.T) {
	s, err := newRepo(t).RewardSummary(context.Background(), rewardNow)
	if err != nil || s.Transactions != 0 || s.Months == nil || s.Projects == nil || s.Orders == nil {
		t.Fatalf("empty summary = %+v, %v; want zero counts and non-nil lists", s, err)
	}
}

func TestImportRewardsKeepsTheNewestReportedBalance(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	at := func(h int) time.Time { return rewardNow.Add(time.Duration(h) * time.Hour) }
	if s, _ := r.RewardSummary(ctx, rewardNow); s.Reported != nil {
		t.Fatalf("before any file: %+v, want no reported balance", s.Reported)
	}

	got, err := r.ImportRewards(ctx, nil, &models.RewardBalance{Points: 1908, RecordedAt: at(0)}, rewardNow)
	if err != nil || !got.BalanceUpdated {
		t.Fatalf("first balance = %+v, %v; want it stored", got, err)
	}
	got, _ = r.ImportRewards(ctx, nil, &models.RewardBalance{Points: 1908, RecordedAt: at(1)}, rewardNow)
	if got.BalanceUpdated {
		t.Error("the same points a day later is not a change")
	}
	got, _ = r.ImportRewards(ctx, nil, &models.RewardBalance{Points: 1700, RecordedAt: at(-5)}, rewardNow)
	if got.BalanceUpdated {
		t.Error("an older reading must not replace a newer one")
	}
	s, _ := r.RewardSummary(ctx, rewardNow)
	if s.Reported == nil || s.Reported.Points != 1908 || !s.Reported.RecordedAt.Equal(at(1)) {
		t.Fatalf("reported = %+v, want 1908 as of the later reading", s.Reported)
	}
	got, _ = r.ImportRewards(ctx, nil, &models.RewardBalance{Points: 1950, RecordedAt: at(2)}, rewardNow)
	if s, _ = r.RewardSummary(ctx, rewardNow); !got.BalanceUpdated || s.Reported.Points != 1950 {
		t.Errorf("a newer reading with other points should replace it: %+v %+v", got, s.Reported)
	}
}
