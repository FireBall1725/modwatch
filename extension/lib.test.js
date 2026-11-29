// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (C) 2026 FireBall1725

const test = require('node:test')
const assert = require('node:assert/strict')
const { buildTransaction, markOrderOnce, toCsv, toJson } = require('./lib.js')

const breakdown = (...pairs) => ({ projectsBreakdown: pairs.map(([projectName, points]) => ({ projectName, points, slug: projectName.toLowerCase() })) })
const day = (change, b) => buildTransaction({ id: 1, type: 1, pointChange: change, dateCreated: '2026-11-29T05:21:13.23Z' }, b)

test('a points day keeps its projects under one transaction', () => {
  const t = day(3, breakdown(['Mod A', 2], ['Mod B', 1]))
  assert.equal(t.type, 'Points generated')
  assert.deepEqual(t.projects.map((p) => [p.name, p.points]), [['Mod A', 2], ['Mod B', 1]])
  assert.deepEqual(t.notes, [])
})

test('a mismatch between projects and the transaction total is flagged', () => {
  assert.match(day(9, breakdown(['Mod A', 2])).notes[0], /add up to/)
})

test('a points transaction with no breakdown is flagged', () => {
  assert.deepEqual(day(1, null).notes, ['no breakdown found'])
})

test('server points are their own type with their own breakdown', () => {
  const t = buildTransaction({ id: 2, type: 13, pointChange: 0.0094, dateCreated: 'x' }, breakdown(['Mod A', 0.0094]))
  assert.equal(t.type, 'Server points generated')
  assert.deepEqual(t.notes, [])
})

test('an order spends pointChange times quantity, and counts once', () => {
  const mk = (id, type, date) => buildTransaction({
    id, type, pointChange: 1, dateCreated: date, order: { id: 23962, quantity: 5833, item: '$0.05 Employee Reimbursement' },
  }, null)
  const fulfilled = mk(2, 8, '2016-04-12T00:00:00Z')
  const placed = mk(1, 5, '2016-04-09T00:00:00Z')
  markOrderOnce([fulfilled, placed])
  assert.equal(placed.status, 'Placed')
  assert.equal(placed.points_spent, 5833)
  assert.equal(placed.cash_value, 291.65)
  assert.equal(fulfilled.status, 'Fulfilled')
  assert.equal(fulfilled.points_spent, null)
})

test('a $5 order of 7 spends 700 points, not 7', () => {
  const t = buildTransaction({ id: 3, type: 5, pointChange: 100, dateCreated: 'x', order: { id: 9, quantity: 7, item: '$5 Paypal Order' } }, null)
  assert.equal(t.points_spent, 700)
  assert.equal(t.cash_value, 35)
})

test('an unknown type is kept and flagged', () => {
  const t = buildTransaction({ id: 4, type: 99, pointChange: 1, dateCreated: 'x' }, null)
  assert.equal(t.type, 'Unknown (99)')
  assert.match(t.notes[0], /unknown type 99/)
})

test('toCsv writes one row per project and quotes commas and quotes', () => {
  const lines = toCsv([day(2, breakdown(['Create: "Turbo", lifts', 2]))]).trim().split('\r\n')
  assert.equal(lines.length, 2)
  assert.match(lines[1], /"Create: ""Turbo"", lifts"/)
})

test('toJson carries the balance when it has one', () => {
  const t = [day(2, breakdown(['Mod A', 2]))]
  const out = JSON.parse(toJson(t, { points: 1908, at: '2026-11-29T18:00:00.000Z' }, new Date(0)))
  assert.equal(out.balance_points, 1908)
  assert.equal(out.balance_at, '2026-11-29T18:00:00.000Z')
  assert.equal('balance_points' in JSON.parse(toJson(t, null, new Date(0))), false)
})

test('toJson wraps the transactions with a schema version', () => {
  const out = JSON.parse(toJson([day(2, breakdown(['Mod A', 2]))], null, new Date(0)))
  assert.equal(out.schema_version, 2)
  assert.equal(out.count, 1)
  assert.equal(out.transactions[0].projects[0].name, 'Mod A')
})
