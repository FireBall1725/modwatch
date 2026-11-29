// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

import { useTranslation } from "react-i18next";
import Card from "../../components/ui/Card";
import RelativeTime from "../../components/ui/RelativeTime";
import { formatMoney, formatPoints, MASK_POINTS, maskMoney, NO_VALUE, USD_PER_POINT } from "../../lib/format";
import { useHideMoney } from "../../lib/privacyPref";
import type { Rewards, RevenueItem } from "../../lib/types";

// The two platforms' own colours, from the theme.
const CF = "var(--color-cf)";
const MR = "var(--color-mr)";

interface Figure {
  label: string;
  value: string;
}

function Section({
  color,
  name,
  headline,
  headlineLabel,
  sub,
  figures,
  bars,
  barsLabel,
  note,
}: {
  color: string;
  name: string;
  headline: string;
  headlineLabel: string;
  /** A smaller line under the headline, such as the points behind the dollars. */
  sub?: string;
  figures: Figure[];
  bars: { key: string; label: string; height: number; faded: boolean }[];
  barsLabel: string;
  note?: React.ReactNode;
}) {
  return (
    <section className="min-w-0 border-l-4 pl-3" style={{ borderColor: color }}>
      <h3 className="text-sm font-semibold" style={{ color }}>
        {name}
      </h3>
      <p className="mt-2 text-xs text-muted">{headlineLabel}</p>
      <p className="num text-2xl font-semibold text-ink">{headline}</p>
      {sub && <p className="num text-xs text-muted">{sub}</p>}
      <dl className="mt-3 grid grid-cols-3 gap-3 text-xs">
        {figures.map((f) => (
          <div key={f.label}>
            <dt className="text-muted">{f.label}</dt>
            <dd className="num mt-0.5 text-sm text-ink">{f.value}</dd>
          </div>
        ))}
      </dl>
      {bars.length > 0 && (
        <div className="mt-4">
          <p className="text-xs text-muted">{barsLabel}</p>
          <ul className="mt-2 flex h-14 items-end gap-1">
            {bars.map((b) => (
              <li key={b.key} className="flex h-full flex-1 items-end" title={b.label}>
                <span
                  className="block w-full rounded-sm"
                  style={{ height: `${b.height}%`, background: color, opacity: b.faded ? 0.25 : 1 }}
                />
                <span className="sr-only">{b.label}</span>
              </li>
            ))}
          </ul>
        </div>
      )}
      {note && <p className="mt-3 text-xs text-faint">{note}</p>}
    </section>
  );
}

/** One card for everything the author earns: CurseForge's points and Modrinth's dollars. Hide amounts masks both. */
export default function RevenueCard({ modrinth, rewards }: { modrinth: RevenueItem | null; rewards: Rewards | null }) {
  const { t } = useTranslation("overview");
  const [hidden] = useHideMoney();
  const usd = (n: number, currency: string) => (hidden ? maskMoney(currency) : formatMoney(n, currency));
  const pts = (n: number) => (hidden ? MASK_POINTS : formatPoints(n));

  const cfShown = rewards?.imported === true;
  const mrShown = modrinth !== null;
  if (!cfShown && !mrShown) return null;

  const cfMonths = (rewards?.months ?? []).slice(-12);
  const cfMax = Math.max(...cfMonths.map((m) => m.points), 0);
  // What the orders placed this year were worth; the ledger has no withdrawal date other than the order's.
  const thisYear = new Date().getUTCFullYear();
  const redeemedThisYear = (rewards?.orders ?? [])
    .filter((o) => new Date(o.placedAt).getUTCFullYear() === thisYear)
    .reduce((t, o) => t + (o.value ?? 0), 0);
  const mrMax = Math.max(...(modrinth?.months ?? []).map((m) => m.amount), 0);
  // Both platforms in US dollars, month by month, so they can share one chart.
  const merged = (() => {
    if (!cfShown || !mrShown || !rewards || !modrinth || modrinth.currency !== "USD") return null;
    const byMonth = new Map<string, { month: string; cf: number; mr: number }>();
    const row = (month: string) => byMonth.get(month) ?? { month, cf: 0, mr: 0 };
    for (const m of rewards.months) byMonth.set(m.month, { ...row(m.month), cf: m.points * USD_PER_POINT });
    for (const m of modrinth.months) byMonth.set(m.month, { ...row(m.month), mr: m.amount });
    return [...byMonth.values()].sort((a, b) => a.month.localeCompare(b.month)).slice(-12);
  })();
  const mergedMax = Math.max(...(merged ?? []).map((m) => m.cf + m.mr), 0);
  const mergedTotal = (merged ?? []).reduce((t, m) => t + m.cf + m.mr, 0);
  const height = (v: number, max: number) => (hidden ? 30 : max > 0 ? Math.max(4, (v / max) * 100) : 4);

  return (
    <Card id="revenue" title={t("revenue.title")} description={t("revenue.description")} padded={false}>
      <div className="space-y-5 px-4 pb-4 pt-3 sm:px-5">
        {merged && merged.length > 0 && (
          <section aria-label={t("revenue.combined")}>
            <p className="text-xs text-muted">{t("revenue.combinedTotal", { count: merged.length })}</p>
            <p className="num text-2xl font-semibold text-ink">{usd(mergedTotal, "USD")}</p>
            <ul className="mt-2 flex h-20 items-end gap-1">
              {merged.map((m) => {
                const total = m.cf + m.mr;
                const share = hidden || total <= 0 ? 0.5 : m.cf / total;
                const h = hidden ? 30 : mergedMax > 0 ? Math.max(4, (total / mergedMax) * 100) : 4;
                return (
                  <li
                    key={m.month}
                    className="flex h-full flex-1 items-end"
                    title={`${m.month}: ${usd(total, "USD")} (${t("revenue.curseforge")} ${usd(m.cf, "USD")}, ${t("revenue.modrinth")} ${usd(m.mr, "USD")})`}
                  >
                    <span className="flex w-full flex-col-reverse overflow-hidden rounded-sm" style={{ height: `${h}%`, opacity: hidden ? 0.4 : 1 }}>
                      <span style={{ flexGrow: share, background: CF }} />
                      <span style={{ flexGrow: 1 - share, background: MR }} />
                    </span>
                    <span className="sr-only">{`${m.month}: ${usd(total, "USD")}`}</span>
                  </li>
                );
              })}
            </ul>
            <p className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted">
              <span className="inline-flex items-center gap-1.5">
                <span className="inline-block h-2 w-2 rounded-sm" style={{ background: CF }} />
                {t("revenue.curseforge")}
              </span>
              <span className="inline-flex items-center gap-1.5">
                <span className="inline-block h-2 w-2 rounded-sm" style={{ background: MR }} />
                {t("revenue.modrinth")}
              </span>
              <span className="text-faint">{t("revenue.rate", { rate: USD_PER_POINT.toFixed(2) })}</span>
            </p>
          </section>
        )}
        {cfShown && rewards && (
          <Section
            color={CF}
            name={t("revenue.curseforge")}
            headlineLabel={t("revenue.available")}
            headline={usd(rewards.balance * USD_PER_POINT, "USD")}
            sub={t("revenue.pointsLeft", { points: pts(rewards.balance) })}
            figures={[
              { label: t("revenue.pending"), value: NO_VALUE },
              { label: t("revenue.withdrawnYtd"), value: usd(redeemedThisYear, "USD") },
              { label: t("revenue.withdrawnLifetime"), value: usd(rewards.redeemedValue, "USD") },
            ]}
            bars={cfMonths.map((m) => ({
              key: m.month,
              label: `${m.month}: ${usd(m.points * USD_PER_POINT, "USD")}`,
              height: height(m.points, cfMax),
              faded: !hidden && m.points <= 0,
            }))}
            barsLabel={t("revenue.months", { count: cfMonths.length })}
            note={
              <>
                {t("revenue.cfExpired", { points: pts(rewards.expired) })}{" "}
                {rewards.reportedBalance !== null &&
                  (Math.abs(rewards.balance - rewards.reportedBalance) < 1 ? t("revenue.cfMatches") : t("revenue.cfDiffers"))}
              </>
            }
          />
        )}
        {mrShown && modrinth && (
          <Section
            color={MR}
            name={t("revenue.modrinth")}
            headlineLabel={t("revenue.available")}
            headline={usd(modrinth.available, modrinth.currency)}
            figures={[
              { label: t("revenue.pending"), value: usd(modrinth.pending, modrinth.currency) },
              { label: t("revenue.withdrawnYtd"), value: usd(modrinth.withdrawnYtd, modrinth.currency) },
              { label: t("revenue.withdrawnLifetime"), value: usd(modrinth.withdrawnLifetime, modrinth.currency) },
            ]}
            bars={modrinth.months.map((m) => ({
              key: m.month,
              label: `${m.month}: ${usd(m.amount, modrinth.currency)}`,
              height: height(m.amount, mrMax),
              faded: !hidden && m.amount <= 0,
            }))}
            barsLabel={t("revenue.months", { count: modrinth.months.length })}
            note={
              <>
                {t("revenue.updated")} <RelativeTime iso={modrinth.fetchedAt} />.
              </>
            }
          />
        )}
      </div>
    </Card>
  );
}
