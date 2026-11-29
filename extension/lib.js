// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

const SCHEMA_VERSION = 2

// The console's numeric transaction types, as its Transactions page labels them.
const TYPES = {
  1: 'Points generated',
  2: 'Transferred to user',
  5: 'Order placed',
  7: 'Points expired',
  8: 'Order fulfilled',
  11: 'Order sent to accounting',
  13: 'Server points generated',
}
const STATUSES = { 5: 'Placed', 8: 'Fulfilled', 11: 'Sent to accounting' }
const HAS_BREAKDOWN = new Set([1, 13])

const COLUMNS = [
  'id', 'date', 'type_code', 'type', 'status', 'project', 'project_slug', 'project_points', 'points_change',
  'order_id', 'item', 'quantity', 'points_spent', 'cash_value', 'notes',
]

const round = (n, places) => Math.round(n * 10 ** places) / 10 ** places

// An order item reads "$5 Paypal Order" or "$0.05 Employee Reimbursement"; the leading figure is the price per unit.
const unitPrice = (item) => {
  const m = /^\$(\d+(?:\.\d+)?)/.exec(String(item ?? ''))
  return m ? Number(m[1]) : null
}

// item: one entry of /_api/transactions. breakdown: the /_api/transactions/breakdown/<id> body, or null.
// On an order, pointChange is points per unit, so the points spent are pointChange times quantity.
function buildTransaction(item, breakdown) {
  const notes = []
  const code = item.type
  if (!(code in TYPES)) notes.push(`unknown type ${code}`)

  const projects = (breakdown?.projectsBreakdown ?? []).map((p) => ({ name: p.projectName, slug: p.slug, points: p.points }))
  if (HAS_BREAKDOWN.has(code)) {
    if (projects.length === 0) {
      notes.push('no breakdown found')
    } else {
      const sum = projects.reduce((t, p) => t + (p.points ?? 0), 0)
      if (Math.abs(sum - item.pointChange) > 0.001) notes.push(`projects add up to ${sum.toFixed(4)} but the transaction says ${item.pointChange}`)
    }
  }

  let order = null
  let pointsSpent = null
  let cashValue = null
  if (item.order) {
    const price = unitPrice(item.order.item)
    order = { id: item.order.id, item: item.order.item, quantity: item.order.quantity, unit_price: price }
    pointsSpent = round(item.pointChange * item.order.quantity, 4)
    cashValue = price === null ? null : round(price * item.order.quantity, 2)
    if (price === null) notes.push(`no price in item "${item.order.item}"`)
  }

  return {
    id: item.id, date: item.dateCreated, type_code: code, type: TYPES[code] ?? `Unknown (${code})`,
    status: STATUSES[code] ?? null, points_change: item.pointChange,
    order, points_spent: pointsSpent, cash_value: cashValue, projects, notes,
  }
}

// An order appears as Placed, Sent to accounting and Fulfilled; only the earliest one carries the points and cash.
function markOrderOnce(transactions) {
  const seen = new Set()
  const orders = transactions.filter((t) => t.order)
  orders.sort((a, b) => String(a.date).localeCompare(String(b.date)))
  for (const t of orders) {
    if (seen.has(t.order.id)) {
      t.points_spent = null
      t.cash_value = null
    } else {
      seen.add(t.order.id)
    }
  }
  return transactions
}

// A transaction with a breakdown becomes one row per project; any other becomes a single row.
function flatten(t) {
  const base = {
    id: t.id, date: t.date, type_code: t.type_code, type: t.type, status: t.status ?? '',
    order_id: t.order?.id ?? '', item: t.order?.item ?? '', quantity: t.order?.quantity ?? '',
    notes: t.notes.join('; '),
  }
  if (t.projects.length > 0) {
    return t.projects.map((p) => ({ ...base, project: p.name, project_slug: p.slug, project_points: p.points }))
  }
  return [{ ...base, points_change: t.points_change, points_spent: t.points_spent ?? '', cash_value: t.cash_value ?? '' }]
}

function csvCell(v) {
  const s = v == null ? '' : String(v)
  return /[",\r\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s
}

function toCsv(transactions) {
  const lines = [COLUMNS.join(',')]
  for (const t of transactions) {
    for (const r of flatten(t)) lines.push(COLUMNS.map((c) => csvCell(r[c])).join(','))
  }
  return lines.join('\r\n') + '\r\n'
}

// balance: { points, at } as the console reported it, or null when it could not be read.
function toJson(transactions, balance = null, exportedAt = new Date()) {
  return JSON.stringify({
    schema_version: SCHEMA_VERSION,
    source: 'authors.curseforge.com',
    exported_at: exportedAt.toISOString(),
    ...(balance ? { balance_points: balance.points, balance_at: balance.at } : {}),
    count: transactions.length,
    transactions,
  }, null, 2)
}

if (typeof module !== 'undefined') {
  module.exports = { COLUMNS, HAS_BREAKDOWN, buildTransaction, markOrderOnce, flatten, toCsv, toJson }
}
