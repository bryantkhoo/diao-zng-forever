import assert from 'node:assert/strict'
import { once } from 'node:events'
const url = process.env.URL || 'http://127.0.0.1:8097'
const timeout = setTimeout(() => {
  throw Error('No update')
}, 6000)
async function enter(command) {
  const ws = new WebSocket(url.replace(/^http/, 'ws') + '/ws')
  await once(ws, 'open')
  const response = read(ws)
  ws.send(JSON.stringify(command))
  return [ws, await response]
}
async function read(ws) {
  return JSON.parse((await once(ws, 'message'))[0].data)
}
function check(a, b) {
  assert.deepEqual(a.players, b.players)
  assert.deepEqual(
    a.players.slice(0, 2).map((p) => p.name),
    ['Lin', 'May'],
  )
  assert.equal(a.you, 0)
  assert.equal(b.you, 1)
  assert(!JSON.stringify(b).includes(a.token))
}
const [host, a] = await enter({ type: 'create', name: 'Lin' })
const update = read(host)
const [guest, b] = await enter({ type: 'join', code: a.code, name: 'May', seat: 0 })
const both = await update
check(both, b)
assert.throws(() => check(both, { ...b, leak: a.token }))
assert.throws(() => check(both, { ...b, you: 0 }))
guest.close()
const [back, c] = await enter({ type: 'join', code: a.code, token: b.token })
check(both, c)
assert.equal(c.token, b.token)
const replaced = once(back, 'close')
const [again, d] = await enter({ type: 'join', code: a.code, token: b.token })
check(both, d)
assert.equal((await replaced)[0].code, 1008)
again.close()
host.close()
clearTimeout(timeout)
console.log(
  'Distinct seats, shared roster and private return passed',
  await (await fetch(url + '/health')).text(),
)
