// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

package repository

import (
	"context"
	"database/sql"
	"errors"
)

// MergeCatalogEntries folds entry from into entry into and deletes from. The target keeps its name, flags and every link it
// already has; it takes the CurseForge and Modrinth projects, the label, the issues repository and the version pattern
// that it lacks. Both holding a project on the same platform is rejected, since one would be dropped. The merged entry is
// hand-made, so auto-linking leaves it alone. It returns *InvalidError for a rejected merge and ErrNotFound for an unknown slug.
func (r *Repo) MergeCatalogEntries(ctx context.Context, into, from string) error {
	if into == from {
		return invalid("can't merge an entry into itself")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	dst, err := scanEntry(tx.QueryRowContext(ctx, `SELECT `+entryColumns+` FROM catalog WHERE slug = $1`, into))
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	src, err := scanEntry(tx.QueryRowContext(ctx, `SELECT `+entryColumns+` FROM catalog WHERE slug = $1`, from))
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	if dst.CurseForgeID != nil && src.CurseForgeID != nil {
		return invalid("%s and %s both have a CurseForge project; unlink one first", dst.Name, src.Name)
	}
	if dst.ModrinthID != nil && src.ModrinthID != nil {
		return invalid("%s and %s both have a Modrinth project; unlink one first", dst.Name, src.Name)
	}

	if dst.CurseForgeID == nil {
		dst.CurseForgeID = src.CurseForgeID
	}
	if dst.ModrinthID == nil {
		dst.ModrinthID = src.ModrinthID
	}
	if dst.GitHubLabel == nil {
		dst.GitHubLabel = src.GitHubLabel
	}
	if dst.GitHubRepo == nil {
		dst.GitHubRepo = src.GitHubRepo
	}
	if dst.VersionRegex == nil {
		dst.VersionRegex = src.VersionRegex
	}
	dst.Auto = false

	// The source goes first: the label and repository indexes are unique, and the target is about to take them.
	// A dismissal carries over unless the target already has one of that kind.
	if _, err := tx.ExecContext(ctx, `
		UPDATE attention_dismissals SET mod_slug = $1
		WHERE mod_slug = $2 AND kind NOT IN (SELECT kind FROM attention_dismissals WHERE mod_slug = $1)`, into, from); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM attention_dismissals WHERE mod_slug = $1`, from); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM catalog WHERE slug = $1`, from); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE catalog SET curseforge_id = $1, modrinth_id = $2, github_label = $3, github_repo = $4, version_regex = $5, auto = $6 WHERE slug = $7`,
		dst.CurseForgeID, dst.ModrinthID, dst.GitHubLabel, dst.GitHubRepo, dst.VersionRegex, dst.Auto, into); err != nil {
		return err
	}
	return tx.Commit()
}
