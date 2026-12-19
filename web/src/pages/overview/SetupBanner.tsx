// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import Icon from '../../components/ui/Icon'

/** Setup problems, such as a missing token. Shown above everything else on the page, with a link to Settings. */
export default function SetupBanner({ problems }: { problems: string[] }) {
  const { t } = useTranslation('overview')
  if (problems.length === 0) return null
  return (
    <section aria-labelledby="overview-setup" role="alert" className="rounded-xl border border-line bg-surface px-4 py-3.5 sm:px-5">
      <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
        <Icon name="problem" size={18} className="shrink-0 text-bad" />
        <div className="min-w-0 flex-1 basis-64">
          <h2 id="overview-setup" className="text-sm font-semibold text-ink">
            {t('setup.title', { count: problems.length })}
          </h2>
          <ul className="text-sm text-muted">
            {problems.map((p) => (
              <li key={p}>{p}</li>
            ))}
          </ul>
        </div>
        <Link to="/settings" className="inline-flex min-h-9 items-center gap-1.5 rounded-md border border-line-strong px-3 text-sm font-medium text-ink hover:bg-sunk">
          {t('setup.open')}
          <Icon name="arrow_right" size={14} />
        </Link>
      </div>
    </section>
  )
}
