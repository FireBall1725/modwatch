// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

import { useTranslation } from 'react-i18next'
import Card from '../../components/ui/Card'
import { formatPoints, MASK_POINTS } from '../../lib/format'
import { useHideMoney } from '../../lib/privacyPref'
import type { ModRewards } from '../../lib/types'

/** The points CurseForge paid out for this mod. Hidden with Hide amounts, like the rest of the revenue. */
export default function RewardsPanel({ rewards }: { rewards: ModRewards }) {
  const { t } = useTranslation('modDetail')
  const [hidden] = useHideMoney()
  if (!rewards.imported) return null
  const show = (n: number) => (hidden ? MASK_POINTS : formatPoints(n))
  return (
    <Card title={t('rewards.title')} description={t('rewards.description')} id="rewards">
      <div className="flex gap-6">
        <div className="min-w-0 border-l-4 border-cf pl-3">
          <p className="text-xs text-muted">{t('rewards.allTime')}</p>
          <p className="num text-2xl font-semibold text-cf">{show(rewards.points)}</p>
        </div>
        <div className="min-w-0 border-l-4 border-cf/50 pl-3">
          <p className="text-xs text-muted">{t('rewards.last30')}</p>
          <p className="num text-2xl font-semibold text-ink">{show(rewards.last30Days)}</p>
        </div>
      </div>
      {rewards.points === 0 && <p className="mt-3 text-sm text-muted">{t('rewards.none')}</p>}
    </Card>
  )
}
