// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import Button from "../../components/ui/Button";
import Dialog from "../../components/ui/Dialog";
import Select from "../../components/ui/Select";
import type { CatalogEntry } from "../../lib/types";
import { mergeTargets, platformsOf } from "./logic";

interface Props {
  entry: CatalogEntry;
  entries: CatalogEntry[];
  busy: boolean;
  onClose: () => void;
  /** Resolves when the merge is saved; rejects with the reason it was refused. */
  onMerge: (into: CatalogEntry) => Promise<void>;
}

/** Picks the entry that absorbs `entry`. The one you pick keeps its name and settings. */
export default function MergeDialog({ entry, entries, busy, onClose, onMerge }: Props) {
  const { t } = useTranslation("settings");
  const { t: tc } = useTranslation("common");
  const targets = useMemo(() => mergeTargets(entry, entries), [entry, entries]);
  const [slug, setSlug] = useState(targets[0]?.slug ?? "");
  const [failure, setFailure] = useState<string | null>(null);
  const target = targets.find((e) => e.slug === slug);

  const submit = async () => {
    if (!target) return;
    setFailure(null);
    try {
      await onMerge(target);
    } catch (e) {
      setFailure(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <Dialog
      open
      onClose={onClose}
      title={t("merge.title", { name: entry.name })}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {tc("word.cancel")}
          </Button>
          <Button variant="primary" loading={busy} disabled={!target} onClick={() => void submit()}>
            {t("merge.confirm")}
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {failure && (
          <p role="alert" className="rounded-md border border-bad/30 bg-bad-soft px-3 py-2 text-sm text-ink">
            {t("registry.failed", { message: failure })}
          </p>
        )}
        {targets.length === 0 ? (
          <p className="text-sm text-muted">{t("merge.none")}</p>
        ) : (
          <>
            <p className="text-sm text-muted">{t("merge.body", { name: entry.name })}</p>
            <Select
              label={t("merge.into")}
              value={slug}
              onChange={setSlug}
              options={targets.map((e) => ({
                value: e.slug,
                label: `${e.name} (${platformsOf(e) || t("merge.noPlatform")})`,
              }))}
            />
            {target && (
              <p className="text-xs text-faint">
                {t("merge.result", { name: target.name, slug: entry.slug })}
              </p>
            )}
          </>
        )}
      </div>
    </Dialog>
  );
}
