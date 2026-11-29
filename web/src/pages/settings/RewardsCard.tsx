// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

import { useRef, useState, type ChangeEvent } from "react";
import { useTranslation } from "react-i18next";
import { useApi } from "../../hooks/useApi";
import { api } from "../../lib/api";
import { formatCount, formatMoney, formatPoints, MASK_POINTS, maskMoney } from "../../lib/format";
import { useHideMoney } from "../../lib/privacyPref";
import Button from "../../components/ui/Button";
import Card from "../../components/ui/Card";
import ErrorState from "../../components/ui/ErrorState";
import RelativeTime from "../../components/ui/RelativeTime";
import Skeleton from "../../components/ui/Skeleton";

/** Imports the file the browser extension exports from the CurseForge author console, and shows what it holds. */
export default function RewardsCard() {
  const { t } = useTranslation("settings");
  const [hidden] = useHideMoney();
  const rewards = useApi(api.rewards, []);
  const input = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState<{ tone: "ok" | "bad"; text: string } | null>(null);

  const points = (n: number) => (hidden ? MASK_POINTS : formatPoints(n));
  const usd = (n: number) => (hidden ? maskMoney("USD") : formatMoney(n, "USD"));

  async function onPick(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;
    setBusy(true);
    setNotice(null);
    try {
      const r = await api.rewardsImport(file);
      setNotice({
        tone: "ok",
        text: t("rewards.done", { added: r.added, updated: r.updated, unchanged: r.unchanged }),
      });
      await rewards.reload();
    } catch (err) {
      setNotice({ tone: "bad", text: err instanceof Error ? err.message : String(err) });
    } finally {
      setBusy(false);
    }
  }

  const d = rewards.data;
  // CurseForge shows whole points, rounded down, so the ledger agrees when it is within one point above.
  const matches = d?.reportedBalance != null && Math.abs(d.balance - d.reportedBalance) < 1;
  const max = d ? Math.max(...d.months.map((m) => m.points), 0) : 0;
  const figures = d
    ? [
        { key: "earned", value: points(d.earned) },
        { key: "expired", value: points(d.expired) },
        { key: "transferred", value: points(d.transferred) },
        { key: "spent", value: points(d.spent) },
        { key: "balance", value: points(d.balance) },
        { key: "redeemedValue", value: usd(d.redeemedValue) },
      ]
    : [];

  return (
    <Card
      id="rewards"
      title={t("rewards.title")}
      description={t("rewards.description")}
      actions={
        <>
          <input
            ref={input}
            type="file"
            accept="application/json,.json"
            className="sr-only"
            tabIndex={-1}
            aria-label={t("rewards.file")}
            onChange={(e) => void onPick(e)}
          />
          <Button
            variant="primary"
            size="sm"
            icon="plus"
            loading={busy}
            onClick={() => input.current?.click()}
          >
            {busy ? t("rewards.importing") : t("rewards.import")}
          </Button>
        </>
      }
    >
      {notice && (
        <p
          role={notice.tone === "bad" ? "alert" : "status"}
          className={
            notice.tone === "bad"
              ? "mt-3 rounded-md border border-bad/30 bg-bad-soft px-3 py-2 text-sm text-ink"
              : "mt-3 rounded-md border border-ok/30 bg-ok-soft px-3 py-2 text-sm text-ink"
          }
        >
          {notice.text}
        </p>
      )}

      {rewards.loading ? (
        <div className="mt-3 space-y-3">
          <Skeleton className="h-6" />
          <Skeleton className="h-6" />
          <Skeleton className="h-24" />
        </div>
      ) : rewards.error && !d ? (
        <ErrorState error={rewards.error} onRetry={() => void rewards.reload()} compact className="mt-3" />
      ) : !d || !d.imported ? (
        <div className="mt-3 text-sm text-muted">
          <p>{t("rewards.empty")}</p>
          <p className="mt-2">{t("rewards.howTo")}</p>
        </div>
      ) : (
        <>
          <dl className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-3">
            {figures.map((f) => (
              <div key={f.key}>
                <dt className="text-xs text-muted">{t(`rewards.${f.key}`)}</dt>
                <dd className="num mt-0.5 text-lg font-semibold text-ink">{f.value}</dd>
              </div>
            ))}
          </dl>
          {d.expiries.length > 0 && (
            <div className="mt-4">
              <h3 className="text-sm font-medium text-ink">{t("rewards.expiries")}</h3>
              <ul className="mt-1 divide-y divide-line text-sm">
                {d.expiries.map((e) => (
                  <li key={e.at} className="flex justify-between gap-4 py-1.5">
                    <span className="text-muted">
                      <RelativeTime iso={e.at} />
                    </span>
                    <span className="num text-ink">{t("rewards.expiryRow", { points: points(e.points) })}</span>
                  </li>
                ))}
              </ul>
            </div>
          )}
          {d.reportedBalance !== null && (
            <p
              className={`mt-2 text-xs ${matches ? "text-ok" : "font-medium text-bad"}`}
              role={matches ? undefined : "alert"}
            >
              {matches
                ? t("rewards.matches", { points: points(d.reportedBalance) })
                : t("rewards.differs", {
                    reported: points(d.reportedBalance),
                    computed: points(d.balance),
                  })}{" "}
              {d.reportedAt && <RelativeTime iso={d.reportedAt} />}
            </p>
          )}
          <p className="mt-2 text-xs text-faint">
            {t("rewards.balanceNote")} {t("rewards.covers", { total: formatCount(d.transactions) })}{" "}
            {d.changedAt && (
              <>
                {t("rewards.changed")} <RelativeTime iso={d.changedAt} />.
              </>
            )}
          </p>

          {d.months.length > 0 && (
            <div className="mt-4">
              <p className="text-xs text-muted">{t("rewards.months", { count: d.months.length })}</p>
              <ul aria-label={t("rewards.chart")} className="mt-2 flex h-14 items-end gap-1">
                {d.months.map((m) => (
                  <li
                    key={m.month}
                    className="flex h-full flex-1 items-end"
                    title={`${m.month}: ${points(m.points)}`}
                  >
                    <span
                      className="block w-full rounded-sm bg-cf"
                      style={{
                        height: hidden ? "30%" : `${max > 0 ? Math.max(4, (m.points / max) * 100) : 4}%`,
                        opacity: hidden ? 0.4 : m.points > 0 ? 1 : 0.25,
                      }}
                    />
                    <span className="sr-only">{`${m.month}: ${points(m.points)}`}</span>
                  </li>
                ))}
              </ul>
            </div>
          )}

          {d.projects.length > 0 && (
            <div className="mt-4">
              <h3 className="text-sm font-medium text-ink">{t("rewards.projects")}</h3>
              <table className="mt-1 w-full text-sm">
                <thead className="text-xs text-muted">
                  <tr>
                    <th scope="col" className="py-1 text-left font-normal">{t("rewards.project")}</th>
                    <th scope="col" className="py-1 text-right font-normal">{t("rewards.last30")}</th>
                    <th scope="col" className="py-1 text-right font-normal">{t("rewards.allTime")}</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-line">
                  {d.projects.map((p) => (
                    <tr key={p.slug}>
                      <td className="py-1.5 pr-3 text-ink">{p.name}</td>
                      <td className="num py-1.5 text-right text-muted">{points(p.last30Days)}</td>
                      <td className="num py-1.5 text-right text-ink">{points(p.points)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}

          {d.orders.length > 0 && (
            <div className="mt-4">
              <h3 className="text-sm font-medium text-ink">{t("rewards.orders")}</h3>
              <ul className="mt-1 divide-y divide-line text-sm">
                {d.orders.map((o) => (
                  <li key={o.id} className="flex flex-wrap items-baseline justify-between gap-x-4 py-1.5">
                    <span className="min-w-0 text-ink">
                      {o.item} <span className="text-muted">× {formatCount(o.quantity)}</span>
                      <span className="block text-xs text-faint">
                        {o.status} · <RelativeTime iso={o.placedAt} />
                      </span>
                    </span>
                    <span className="num text-right text-muted">
                      {points(o.points)} {t("rewards.pointsUnit")}
                      {o.value !== null && <span className="block text-xs">{usd(o.value)}</span>}
                    </span>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </>
      )}
    </Card>
  );
}
