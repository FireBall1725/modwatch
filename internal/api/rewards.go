// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/fireball1725/modwatch/internal/models"
)

// rewardsFileVersion is the schema_version of the file the browser extension exports.
const rewardsFileVersion = 2

// maxRewardsFile caps an import. The full history, about 3,900 transactions, is a few megabytes.
const maxRewardsFile = 32 << 20

// rewardsFile is the export of the browser extension in extension/. Unknown fields are ignored.
type rewardsFile struct {
	SchemaVersion int             `json:"schema_version"`
	Transactions  []rewardsFileTx `json:"transactions"`
	// BalancePoints is what CurseForge reported as the balance when the file was exported, taken at BalanceAt.
	BalancePoints *float64 `json:"balance_points"`
	BalanceAt     string   `json:"balance_at"`
}

type rewardsFileTx struct {
	ID           int64   `json:"id"`
	Date         string  `json:"date"`
	TypeCode     int     `json:"type_code"`
	Type         string  `json:"type"`
	Status       *string `json:"status"`
	PointsChange float64 `json:"points_change"`
	Order        *struct {
		ID        int64    `json:"id"`
		Item      string   `json:"item"`
		Quantity  int      `json:"quantity"`
		UnitPrice *float64 `json:"unit_price"`
	} `json:"order"`
	Projects []struct {
		Name   string  `json:"name"`
		Slug   string  `json:"slug"`
		Points float64 `json:"points"`
	} `json:"projects"`
}

// toModel checks one transaction of the file and converts it; the error names what is wrong with it.
func (f rewardsFileTx) toModel() (models.RewardTransaction, error) {
	if f.ID <= 0 {
		return models.RewardTransaction{}, errors.New("it has no id")
	}
	at, err := time.Parse(time.RFC3339Nano, f.Date)
	if err != nil {
		return models.RewardTransaction{}, fmt.Errorf("its date %q is not an RFC 3339 time", f.Date)
	}
	t := models.RewardTransaction{ID: f.ID, At: at.UTC(), TypeCode: f.TypeCode, Type: strings.TrimSpace(f.Type), PointsChange: f.PointsChange}
	if t.Type == "" {
		t.Type = fmt.Sprintf("Type %d", f.TypeCode)
	}
	if f.Status != nil {
		t.Status = *f.Status
	}
	if f.Order != nil {
		if f.Order.ID <= 0 || f.Order.Quantity < 0 {
			return models.RewardTransaction{}, errors.New("its order has no id or a negative quantity")
		}
		t.OrderID, t.Item, t.Quantity, t.UnitPrice = f.Order.ID, f.Order.Item, f.Order.Quantity, f.Order.UnitPrice
	}
	for _, p := range f.Projects {
		slug := strings.TrimSpace(p.Slug)
		if slug == "" {
			return models.RewardTransaction{}, errors.New("a project in it has no slug")
		}
		t.Projects = append(t.Projects, models.RewardProject{Slug: slug, Name: p.Name, Points: p.Points})
	}
	return t, nil
}

type rewardsImportResponse struct {
	Added     int `json:"added"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
	// BalanceUpdated is true when the file moved the balance CurseForge reported.
	BalanceUpdated bool `json:"balanceUpdated"`
}

// importRewards stores the file the browser extension exported. It is safe to repeat: a transaction already stored
// with the same numbers is left alone, a changed one is updated, and nothing is deleted.
func (h *handlers) importRewards(w http.ResponseWriter, r *http.Request) {
	var file rewardsFile
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRewardsFile)).Decode(&file); err != nil {
		var tooBig *http.MaxBytesError
		switch {
		case errors.As(err, &tooBig):
			writeError(w, http.StatusRequestEntityTooLarge, "the file is too large")
		case errors.Is(err, io.EOF):
			writeError(w, http.StatusBadRequest, "the file is empty")
		default:
			writeError(w, http.StatusBadRequest, "the file is not valid JSON")
		}
		return
	}
	if file.SchemaVersion != rewardsFileVersion {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("this is not a rewards export with schema_version %d", rewardsFileVersion))
		return
	}
	txs := make([]models.RewardTransaction, 0, len(file.Transactions))
	for i, ft := range file.Transactions {
		t, err := ft.toModel()
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("transaction %d of the file is invalid: %v", i+1, err))
			return
		}
		txs = append(txs, t)
	}
	var balance *models.RewardBalance
	if file.BalancePoints != nil {
		at, err := time.Parse(time.RFC3339Nano, file.BalanceAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("balance_at %q is not an RFC 3339 time", file.BalanceAt))
			return
		}
		balance = &models.RewardBalance{Points: *file.BalancePoints, RecordedAt: at.UTC()}
	}
	res, err := h.repo.ImportRewards(r.Context(), txs, balance, time.Now())
	if err != nil {
		slog.Error("importing rewards", "error", err)
		writeError(w, http.StatusInternalServerError, "couldn't store the rewards")
		return
	}
	writeJSON(w, http.StatusOK, rewardsImportResponse{Added: res.Added, Updated: res.Updated, Unchanged: res.Unchanged, BalanceUpdated: res.BalanceUpdated})
}

type rewardsMonth struct {
	Month  string  `json:"month"`
	Points float64 `json:"points"`
}

type rewardsProject struct {
	Slug       string  `json:"slug"`
	Name       string  `json:"name"`
	Points     float64 `json:"points"`
	Last30Days float64 `json:"last30Days"`
}

type rewardsExpiry struct {
	At     string  `json:"at"`
	Points float64 `json:"points"`
}

type rewardsOrder struct {
	ID       int64    `json:"id"`
	Item     string   `json:"item"`
	Quantity int      `json:"quantity"`
	Points   float64  `json:"points"`
	Value    *float64 `json:"value"`
	Status   string   `json:"status"`
	PlacedAt string   `json:"placedAt"`
}

type rewardsResponse struct {
	// Imported is false until a file has been imported; every figure is then zero and every list empty.
	Imported      bool    `json:"imported"`
	Transactions  int     `json:"transactions"`
	FirstAt       *string `json:"firstAt"`
	LastAt        *string `json:"lastAt"`
	ChangedAt     *string `json:"changedAt"`
	Earned        float64 `json:"earned"`
	Expired       float64 `json:"expired"`
	Transferred   float64 `json:"transferred"`
	Spent         float64 `json:"spent"`
	RedeemedValue float64 `json:"redeemedValue"`
	Balance       float64 `json:"balance"`
	// ReportedBalance is the balance CurseForge itself gave in the last file that carried one; null before that.
	ReportedBalance *float64         `json:"reportedBalance"`
	ReportedAt      *string          `json:"reportedAt"`
	Months          []rewardsMonth   `json:"months"`
	Projects        []rewardsProject `json:"projects"`
	// Expiries lists each expiry, newest first.
	Expiries []rewardsExpiry `json:"expiries"`
	Orders   []rewardsOrder  `json:"orders"`
}

// rewards answers the imported CurseForge rewards ledger: points earned, spent and left, by month and by project.
func (h *handlers) rewards(w http.ResponseWriter, r *http.Request) {
	s, err := h.repo.RewardSummary(r.Context(), time.Now())
	if err != nil {
		slog.Error("reading rewards", "error", err)
		writeError(w, http.StatusInternalServerError, "couldn't read the rewards")
		return
	}
	out := rewardsResponse{
		Imported: s.Transactions > 0, Transactions: s.Transactions,
		FirstAt: rfc3339Ptr(s.FirstAt), LastAt: rfc3339Ptr(s.LastAt), ChangedAt: rfc3339Ptr(s.ChangedAt),
		Earned: s.Earned, Expired: s.Expired, Transferred: s.Transferred, Spent: s.Spent,
		RedeemedValue: s.RedeemedValue, Balance: s.Balance,
		Months: []rewardsMonth{}, Projects: []rewardsProject{}, Orders: []rewardsOrder{}, Expiries: []rewardsExpiry{},
	}
	for _, e := range s.Expiries {
		out.Expiries = append(out.Expiries, rewardsExpiry{At: rfc3339(e.At), Points: e.Points})
	}
	if s.Reported != nil {
		out.ReportedBalance, out.ReportedAt = &s.Reported.Points, rfc3339Ptr(s.Reported.RecordedAt)
	}
	for _, m := range s.Months {
		out.Months = append(out.Months, rewardsMonth{Month: m.Month, Points: m.Points})
	}
	for _, p := range s.Projects {
		out.Projects = append(out.Projects, rewardsProject{Slug: p.Slug, Name: p.Name, Points: p.Points, Last30Days: p.Last30Days})
	}
	for _, o := range s.Orders {
		out.Orders = append(out.Orders, rewardsOrder{ID: o.ID, Item: o.Item, Quantity: o.Quantity, Points: o.Points, Value: o.Value, Status: o.Status, PlacedAt: rfc3339(o.PlacedAt)})
	}
	writeJSON(w, http.StatusOK, out)
}
