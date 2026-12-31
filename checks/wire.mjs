// Exercise the public socket with four independent connections. Only server
// choices are used. The gameplay preview separately exercises the two-bot UI.
import assert from 'node:assert/strict'
import { once } from 'node:events'
const url = (process.env.URL || 'http://127.0.0.1:8097').replace(/^http/, 'ws') + '/ws'
const clients = []
const timeout = setTimeout(() => {
  throw new Error('room stalled')
}, 30000)
async function connect(c) {
  const ws = new WebSocket(url)
  await once(ws, 'open')
  clients.push(ws)
  return send(ws, c)
}
function send(ws, c) {
  const pending = once(ws, 'message')
  ws.send(JSON.stringify(c))
  return pending.then(([m]) => JSON.parse(m.data))
}
function check(view, i) {
  assert.equal(view.you, i)
  const g = view.game
  assert.deepEqual(
    Object.keys(g).sort(),
    [
      'phase',
      'turn',
      'remaining',
      'last',
      'from',
      'drawn',
      'hand',
      'choices',
      'seats',
      'ledger',
      'winners',
    ].sort(),
  )
  for (const s of g.seats)
    assert.deepEqual(Object.keys(s).sort(), ['count', 'net', 'discards', 'bonus', 'melds'].sort())
  if (g.phase === 'end') assert.deepEqual(g.hand, [])
  else assert.equal(g.hand.length, g.seats[i].count)
  if (g.turn !== i) assert.equal(g.drawn, -1)
  if (g.phase === 'turn' && g.turn !== i) assert.equal(g.choices, null)
}
async function act(i, c) {
  const messages = clients.map((ws) => once(ws, 'message'))
  clients[i].send(JSON.stringify(c))
  const views = (await Promise.all(messages)).map(([m]) => JSON.parse(m.data))
  const pub = views.map((v, i) => {
    check(v, i)
    const { hand, choices, drawn, ...table } = v.game
    return table
  })
  for (const table of pub) assert.deepEqual(table, pub[0])
  return views
}
const a = await connect({ type: 'create', name: 'East' })
for (let i = 1; i < 4; i++) {
  const updates = clients.map((ws) => once(ws, 'message'))
  const v = await connect({ type: 'join', code: a.code, seat: 0, name: 'Guest ' + i })
  await Promise.all(updates)
  assert.equal(v.you, i)
  assert(!JSON.stringify(v).includes(a.token))
}
assert((await send(clients[1], { type: 'deal', decision: 0 })).error)
let views = await act(0, { type: 'deal', decision: 0 })
assert(
  (await send(clients[1], { type: 'play', seat: 0, decision: views[0].decision, choice: 0 })).error,
)
let retried = false
for (let n = 0; n < 500 && views[0].game.phase !== 'end'; n++) {
  const i = views.findIndex((v) => v.game.choices?.length)
  assert(i >= 0)
  const { game, decision } = views[i]
  const cmd = { type: 'play', decision, choice: 0 }
  views = await act(i, cmd)
  if (!retried && ['claim', 'rob'].includes(game.phase) && decision !== views[i].decision) {
    assert((await send(clients[i], cmd)).error)
    retried = true
  }
}
assert(retried)
const end = views[0].game
assert.equal(end.phase, 'end')
assert.equal(
  end.seats.reduce((n, s) => n + s.net, 0),
  0,
)
assert((await send(clients[0], { type: 'play', decision: views[0].decision - 1, choice: 0 })).error)
views = await act(0, { type: 'deal', decision: views[0].decision })
assert.equal(views[0].round, 2)
assert.deepEqual(
  views[0].players.map((p) => p.session),
  end.seats.map((s) => s.net),
)
console.log(
  'Agreed public state, rejected wrong seat and duplicate claim, balanced settlement, rematch',
)
clients.forEach((ws) => ws.close())
clearTimeout(timeout)
