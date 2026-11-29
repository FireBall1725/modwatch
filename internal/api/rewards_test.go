// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const rewardsExport = `{
  "schema_version": 2,
  "transactions": [
    {"id": 1, "date": "2026-11-28T05:18:29.1Z", "type_code": 1, "type": "Points generated", "status": null, "points_change": 3,
     "order": null, "projects": [{"name": "Mod A", "slug": "a", "points": 2}, {"name": "Mod B", "slug": "b", "points": 1}], "notes": []},
    {"id": 2, "date": "2016-04-09T00:25:40Z", "type_code": 5, "type": "Order placed", "status": "Placed", "points_change": 1,
     "order": {"id": 23962, "item": "$0.05 Employee Reimbursement", "quantity": 5833, "unit_price": 0.05}, "projects": []},
    {"id": 3, "date": "2016-04-12T23:57:56Z", "type_code": 8, "type": "Order fulfilled", "status": "Fulfilled", "points_change": 1,
     "order": {"id": 23962, "item": "$0.05 Employee Reimbursement", "quantity": 5833, "unit_price": 0.05}, "projects": []}
  ]
}`

func parseBody[T any](t *testing.T, body string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatalf("%v in %s", err, body)
	}
	return v
}

func TestRewardsImportIsRepeatableAndTheSummaryReadsIt(t *testing.T) {
	h := newServer(t)

	empty := parseBody[rewardsResponse](t, get(t, h, "/api/v1/revenue/curseforge").Body.String())
	if empty.Imported || empty.Months == nil || empty.Projects == nil || empty.Orders == nil {
		t.Fatalf("before an import: %+v; want not imported, with empty lists", empty)
	}

	rec := send(h, http.MethodPost, "/api/v1/revenue/curseforge/import", rewardsExport)
	if rec.Code != http.StatusOK {
		t.Fatalf("import status %d: %s", rec.Code, rec.Body)
	}
	if got := parseBody[rewardsImportResponse](t, rec.Body.String()); got != (rewardsImportResponse{Added: 3}) {
		t.Errorf("first import = %+v, want 3 added", got)
	}
	rec = send(h, http.MethodPost, "/api/v1/revenue/curseforge/import", rewardsExport)
	if got := parseBody[rewardsImportResponse](t, rec.Body.String()); got != (rewardsImportResponse{Unchanged: 3}) {
		t.Errorf("repeat import = %+v, want 3 unchanged", got)
	}

	s := parseBody[rewardsResponse](t, get(t, h, "/api/v1/revenue/curseforge").Body.String())
	if !s.Imported || s.Transactions != 3 || s.Earned != 3 || s.Spent != 5833 || len(s.Orders) != 1 || len(s.Projects) != 2 {
		t.Errorf("summary = %+v", s)
	}
	if s.Orders[0].Status != "Fulfilled" || s.Orders[0].Value == nil || *s.Orders[0].Value != 291.65 {
		t.Errorf("order = %+v", s.Orders[0])
	}
	checkTimes(t, parseBody[any](t, get(t, h, "/api/v1/revenue/curseforge").Body.String()), "rewards")
}

func TestRewardsImportRejectsWhatIsNotAnExport(t *testing.T) {
	h := newServer(t)
	for name, body := range map[string]string{
		"empty":           "",
		"not json":        "nope",
		"wrong version":   `{"schema_version": 1, "transactions": []}`,
		"no id":           `{"schema_version": 2, "transactions": [{"date": "2026-11-28T00:00:00Z", "type_code": 1, "points_change": 1}]}`,
		"bad date":        `{"schema_version": 2, "transactions": [{"id": 1, "date": "28/11/2026", "type_code": 1, "points_change": 1}]}`,
		"project no slug": `{"schema_version": 2, "transactions": [{"id": 1, "date": "2026-11-28T00:00:00Z", "type_code": 1, "points_change": 1, "projects": [{"name": "A", "points": 1}]}]}`,
	} {
		rec := send(h, http.MethodPost, "/api/v1/revenue/curseforge/import", body)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"error"`) {
			t.Errorf("%s: status %d body %s; want a 400 with an error", name, rec.Code, rec.Body)
		}
	}
	if s := parseBody[rewardsResponse](t, get(t, h, "/api/v1/revenue/curseforge").Body.String()); s.Imported {
		t.Error("a rejected file must store nothing")
	}
}

func TestRewardsImportStoresTheReportedBalance(t *testing.T) {
	h := newServer(t)
	body := strings.Replace(rewardsExport, `"schema_version": 2,`, `"schema_version": 2, "balance_points": 1908, "balance_at": "2026-11-29T18:00:00Z",`, 1)
	rec := send(h, http.MethodPost, "/api/v1/revenue/curseforge/import", body)
	if got := parseBody[rewardsImportResponse](t, rec.Body.String()); !got.BalanceUpdated {
		t.Fatalf("import = %+v, want the balance stored", got)
	}
	s := parseBody[rewardsResponse](t, get(t, h, "/api/v1/revenue/curseforge").Body.String())
	if s.ReportedBalance == nil || *s.ReportedBalance != 1908 || s.ReportedAt == nil || *s.ReportedAt != "2026-11-29T18:00:00Z" {
		t.Errorf("reported = %v at %v", s.ReportedBalance, s.ReportedAt)
	}
	bad := strings.Replace(rewardsExport, `"schema_version": 2,`, `"schema_version": 2, "balance_points": 5,`, 1)
	if rec := send(h, http.MethodPost, "/api/v1/revenue/curseforge/import", bad); rec.Code != http.StatusBadRequest {
		t.Errorf("a balance with no time: status %d, want 400", rec.Code)
	}
}
