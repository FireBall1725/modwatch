// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

const PAGE_SIZE = 50
const WORKERS = 4

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

let stopRequested = false

// Same-origin request with the console's own session cookie; retries with a growing pause.
async function api(path) {
  let lastError
  for (let attempt = 1; attempt <= 4; attempt++) {
    try {
      const res = await fetch(path, { credentials: 'same-origin', headers: { Accept: 'application/json' } })
      if (res.ok) return res
      lastError = new Error(`${res.status} from ${path.split('?')[0]}`)
    } catch (e) {
      lastError = e
    }
    await sleep(500 * attempt * attempt)
  }
  throw lastError
}

// What the console shows as My Balance. A failure only leaves the balance out of the file.
async function fetchBalance() {
  try {
    const body = await (await api('/_api/reward-store/user-points')).json()
    return Number.isFinite(body.userPoints) ? { points: body.userPoints, at: new Date().toISOString() } : null
  } catch (e) {
    console.error('Modwatch export: could not read the balance', e)
    return null
  }
}

async function fetchList(say, limit) {
  const items = []
  const seen = new Set()
  for (let start = 0; !stopRequested; start += PAGE_SIZE) {
    const q = new URLSearchParams({ filter: '{}', range: `[${start},${start + PAGE_SIZE - 1}]`, sort: '["DateCreated","DESC"]' })
    const res = await api(`/_api/transactions?${q}`)
    const total = Number((res.headers.get('content-range') ?? '').split('/')[1]) || '?'
    const page = await res.json()
    for (const it of page) if (!seen.has(it.id)) { seen.add(it.id); items.push(it) }
    say(`Listing transactions: ${items.length} of ${total}`)
    if (page.length < PAGE_SIZE || (limit && items.length >= limit)) break
  }
  return limit ? items.slice(0, limit) : items
}

// A few requests at a time, so the console sees roughly what its own page would send.
async function fetchBreakdowns(items, say) {
  const need = items.filter((it) => HAS_BREAKDOWN.has(it.type))
  const out = new Map()
  const failed = new Set()
  let next = 0
  let done = 0
  const worker = async () => {
    while (next < need.length && !stopRequested) {
      const it = need[next++]
      try {
        out.set(it.id, await (await api(`/_api/transactions/breakdown/${it.id}`)).json())
      } catch (e) {
        failed.add(it.id)
        console.error('Modwatch export: breakdown failed', it.id, e)
      }
      say(`Reading breakdowns: ${++done} of ${need.length}`)
    }
  }
  await Promise.all(Array.from({ length: WORKERS }, worker))
  return { out, failed }
}

let format = 'json'

function download(transactions, balance) {
  const json = format === 'json'
  const blob = new Blob([json ? toJson(transactions, balance) : toCsv(transactions)], {
    type: json ? 'application/json' : 'text/csv;charset=utf-8',
  })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = `curseforge-transactions-${new Date().toISOString().slice(0, 10)}.${json ? 'json' : 'csv'}`
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(a.href), 10000)
}

async function exportAll(say, limit) {
  stopRequested = false
  const items = await fetchList(say, limit)
  const balance = await fetchBalance()
  const { out, failed } = await fetchBreakdowns(items, say)
  const transactions = items.map((it) => {
    const t = buildTransaction(it, out.get(it.id) ?? null)
    if (failed.has(it.id)) t.notes.push('breakdown request failed')
    return t
  })
  download(markOrderOnce(transactions), balance)
  const flagged = transactions.filter((t) => t.notes.length).length
  say(`${stopRequested ? 'Stopped. ' : ''}Saved ${transactions.length} transactions${flagged ? `, ${flagged} with notes` : ''}${balance ? '' : '. The balance could not be read'}.`)
}

function mountPanel() {
  const host = document.createElement('div')
  host.style.cssText = 'position:fixed;right:16px;bottom:16px;z-index:2147483647'
  const root = host.attachShadow({ mode: 'open' })
  root.innerHTML = `
    <style>
      div { font: 13px system-ui, sans-serif; background: #1b1b1b; color: #eee; border: 1px solid #444; border-radius: 8px; padding: 10px; width: 230px }
      button { display: block; width: 100%; margin: 6px 0 0; padding: 6px; background: #f16436; color: #fff; border: 0; border-radius: 4px; cursor: pointer }
      button.alt { background: #444 }
      p { margin: 6px 0 0; min-height: 1.2em }
      label { display: block; margin-top: 6px }
      select, input { background: #333; color: #eee; border: 1px solid #555; border-radius: 4px }
      input { width: 60px }
    </style>
    <div><strong>Modwatch export</strong>
      <label>Format <select id="fmt"><option value="json">JSON (nested)</option><option value="csv">CSV (flat)</option></select></label>
      <label>Newest only <input id="limit" type="number" min="1" placeholder="all"></label>
      <button id="go">Export transactions</button>
      <button id="stop" class="alt" hidden>Stop</button>
      <p id="msg"></p></div>`
  const $ = (id) => root.getElementById(id)
  const say = (t) => { $('msg').textContent = t }
  $('fmt').onchange = () => { format = $('fmt').value }
  $('go').onclick = async () => {
    $('go').disabled = true; $('stop').hidden = false
    try {
      await exportAll(say, Number($('limit').value) || 0)
    } catch (e) {
      console.error('Modwatch export failed', e)
      say(`Export failed: ${e.message}`)
    } finally {
      $('go').disabled = false; $('stop').hidden = true
    }
  }
  $('stop').onclick = () => { stopRequested = true; say('Stopping...') }
  document.body.appendChild(host)
}

mountPanel()
