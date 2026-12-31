// Use a separate disposable database. Never run two servers on the same DB.
import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { setTimeout as sleep } from 'node:timers/promises'
import assert from 'node:assert/strict'
assert(process.env.TEST_DATABASE_URL, 'TEST_DATABASE_URL required')
const addr = '127.0.0.1:18097'
let proc
async function start() {
  proc = spawn('.local/dzf', [], {
    stdio: 'inherit',
    env: { ...process.env, ADDR: addr, DATABASE_URL: process.env.TEST_DATABASE_URL },
  })
  for (let n = 0; n < 100; n++) {
    await sleep(50)
    assert.equal(proc.exitCode, null)
    if (
      await fetch('http://' + addr + '/health')
        .then((r) => r.ok)
        .catch(() => false)
    )
      return
  }
  throw Error('server did not start')
}
async function stop() {
  if (proc?.exitCode === null && !proc.killed) {
    proc.kill('SIGKILL')
    await once(proc, 'exit')
  }
}
const timeout = setTimeout(() => {
  proc?.kill()
  throw Error('restart test stalled')
}, 30000)
async function open(cmd) {
  const ws = new WebSocket('ws://' + addr + '/ws')
  await once(ws, 'open')
  const next = once(ws, 'message')
  ws.send(JSON.stringify(cmd))
  return [ws, JSON.parse((await next)[0].data)]
}
try {
  await start()
  let recoveredHand = false
  for (let attempt = 0; attempt < 8; attempt++) {
    const [host, v] = await open({ type: 'create', name: 'Lin' })
    const seats = [host],
      guests = [v]
    for (let i = 1; i < 4; i++) {
      const notices = seats.map((p) => once(p, 'message'))
      const [p, g] = await open({ type: 'join', name: 'Player ' + i, code: v.code })
      await Promise.all(notices)
      seats.push(p)
      guests.push(g)
    }
    async function act(i, cmd) {
      const pending = seats.map((p) => once(p, 'message'))
      seats[i].send(JSON.stringify(cmd))
      return (await Promise.all(pending)).map(([m]) => JSON.parse(m.data))
    }
    let views = await act(0, { type: 'deal', decision: 0 })
    while (views[0].game.phase !== 'end' && !views[0].game.ledger?.length) {
      const i = views.findIndex((v) => v.game.choices?.length)
      views = await act(i, { type: 'play', decision: views[i].decision, choice: 0 })
    }
    if (views[0].game.phase === 'end') {
      seats.forEach((p) => p.close())
      continue
    }
    await stop()
    await start()
    for (const [i, g] of guests.entries()) {
      const [p, recovered] = await open({ type: 'join', code: g.code, token: g.token })
      for (const k of ['decision', 'game', 'players', 'deadline', 'token', 'you'])
        assert.deepEqual(recovered[k], views[i][k])
      p.close()
    }
    recoveredHand = true
    console.log('All four views, ledger and deadline survived process kill after payment')
    break
  }
  assert(recoveredHand, 'No hand paid before settlement')
} finally {
  await stop()
  clearTimeout(timeout)
}
