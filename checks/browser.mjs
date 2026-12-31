// Against a running local build only. Screenshots go to the ignored directory.
import { chromium } from 'playwright-core'
import assert from 'node:assert/strict'
import { mkdir } from 'node:fs/promises'
import { setTimeout as sleep } from 'node:timers/promises'
const url = process.env.URL || 'http://127.0.0.1:8097'
const out = process.env.PREVIEW || '.local/preview'
await mkdir(out, { recursive: true })
const browser = await chromium.launch({ channel: 'chrome', args: ['--enable-unsafe-swiftshader'] })
const pages = await Promise.all(
  [
    { width: 1366, height: 768 },
    { width: 844, height: 390 },
  ].map((viewport, i) => browser.newPage({ viewport, hasTouch: !!i, isMobile: !!i })),
)
const [desktop, phone] = pages
const frames = [[], []],
  errors = []
const latest = (i) => frames[i].at(-1)
function button(p, name) {
  return p.getByRole('button', { name, exact: true })
}
async function until(check, label) {
  for (let n = 0; n < 250; n++) {
    if (errors.length) throw errors[0]
    if (check()) return
    await sleep(40)
  }
  throw Error('Timed out waiting for ' + label)
}
async function shot(p, name) {
  await p.screenshot({ path: out + '/' + name + '.png' })
}
for (const [i, p] of pages.entries()) {
  p.setDefaultTimeout(4000)
  p.on('pageerror', (e) => errors.push(e))
  p.on('websocket', (ws) =>
    ws.on('framereceived', ({ payload }) => {
      const v = JSON.parse(payload)
      if (v.error) {
        errors.push(Error(v.error))
        return
      }
      if (v.emote != null) return
      frames[i].push(v)
    }),
  )
}
function audit() {
  for (const [i, list] of frames.entries())
    for (const v of list) {
      assert.equal(v.you, i)
      assert(!JSON.stringify(v).includes(latest(1 - i).token))
      assert.deepEqual(
        Object.keys(v).sort(),
        [
          'code',
          'token',
          'you',
          'players',
          'host',
          'settings',
          'game',
          'decision',
          'deadline',
          'now',
          'round',
        ].sort(),
      )
      for (const p of v.players)
        assert.deepEqual(
          Object.keys(p).sort(),
          ['name', 'look', 'bot', 'away', 'reserve', 'session'].sort(),
        )
      const g = v.game
      if (!g) continue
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
      assert.equal(g.hand.length, g.seats[i].count)
      for (const s of g.seats)
        assert.deepEqual(
          Object.keys(s).sort(),
          ['count', 'net', 'discards', 'bonus', 'melds'].sort(),
        )
      if (g.phase === 'turn' && g.turn !== i) {
        assert.equal(g.choices, null)
        assert.equal(g.drawn, -1)
      }
      const other = frames[1 - i].find((o) => o.decision === v.decision && o.game)
      if (other) {
        for (const k of [
          'seats',
          'ledger',
          'remaining',
          'turn',
          'phase',
          'winners',
          'last',
          'from',
        ])
          assert.deepEqual(g[k], other.game[k])
        assert.equal(v.deadline, other.deadline)
      }
    }
}
try {
  await desktop.goto(url)
  await desktop.locator('[name=name]').fill('Lin')
  await button(desktop, 'Create room').click()
  await desktop.waitForURL('**/?room=*')
  await phone.goto(desktop.url())
  await phone.locator('[name=name]').fill('Mei')
  await button(phone, 'Join room').tap()
  await until(() => latest(0)?.players[1].name === 'Mei' && latest(1), 'two guests')
  assert.deepEqual(latest(0).settings, latest(1).settings)
  assert.equal(latest(1).players.filter((p) => p.bot).length, 2)
  await shot(desktop, 'lobby')
  await button(desktop, 'Deal hand').click()
  await until(() => latest(1)?.game && latest(0)?.game, 'deal')
  const before = latest(1)
  await phone.reload()
  await until(() => latest(1) !== before, 'reconnect')
  assert.deepEqual(latest(1).game, before.game)
  assert.equal(latest(1).deadline, before.deadline)
  await phone.setViewportSize({ width: 390, height: 844 })
  await phone.getByText('Rotate to landscape').waitFor()
  await phone.setViewportSize({ width: 844, height: 390 })
  await shot(desktop, 'opening')
  let swipe = false,
    claim = false,
    late = false,
    tap = false
  const touch = await phone.context().newCDPSession(phone)
  async function slide(left, finish) {
    const reveal = button(phone, 'Reveal tile')
    const box = await reveal.boundingBox()
    assert.equal(box.x < 422, left)
    const point = (f) => ({ x: box.x + box.width / 2, y: box.y + box.height * (0.9 - f) })
    async function gesture(type, amount) {
      await touch.send('Input.dispatchTouchEvent', {
        type,
        touchPoints: type === 'touchEnd' ? [] : [point(amount)],
      })
    }
    await gesture('touchStart', 0)
    await gesture('touchMove', 0.45)
    await sleep(300)
    assert.match(await reveal.locator('span').getAttribute('style'), /-4\d/)
    await shot(phone, left ? 'left' : 'right')
    if (finish) await gesture('touchMove', 1)
    await gesture('touchEnd', 0)
  }
  const started = Date.now()
  while (latest(0).game.phase !== 'end') {
    if (Date.now() - started > 210000) throw Error('hand stalled')
    if (errors.length) throw errors[0]
    const i = pages.findIndex((_, i) => latest(i).game.choices?.length)
    if (i < 0) {
      await sleep(50)
      continue
    }
    const p = pages[i],
      v = latest(i),
      g = v.game
    const press = (el) => (i ? el.tap() : el.click())
    if (g.drawn >= 0) {
      const reveal = button(p, 'Reveal tile')
      await reveal.waitFor()
      if (i && !swipe) {
        await slide(false, false)
        await button(phone, 'Switch reveal side').tap()
        await slide(true, true)
        swipe = true
        assert.equal(latest(i).deadline, v.deadline)
      } else {
        await press(reveal)
        if (i) tap = true
      }
      await reveal.waitFor({ state: 'hidden' })
    }
    const action = g.choices[0]
    if (action.kind === 'discard') {
      await press(p.locator('[data-index="' + action.tile + '"]'))
    } else if (g.phase === 'claim' && !claim) {
      await p.locator('[data-choice="0"]').waitFor()
      await shot(p, 'claim')
      claim = true
    }
    if (g.remaining < 32 && !late) {
      await shot(phone, 'late')
      await shot(desktop, 'late-desktop')
      late = true
    }
    await press(p.locator('[data-choice="0"]'))
    await until(
      () => latest(i).decision !== v.decision || !latest(i).game.choices?.length,
      'accepted response',
    )
  }
  await until(() => latest(1).game.phase === 'end', 'second result')
  await button(desktop, 'Deal again').waitFor()
  for (const p of pages) {
    await p.locator('.results').waitFor()
    await shot(p, p === desktop ? 'results' : 'phone-results')
    await p.locator('.results section').evaluate((el) => el.scrollIntoView({block:'center'}))
    await shot(p, p === desktop ? 'ledger' : 'phone-ledger')
    assert.equal(await p.locator('.results li').count(), latest(0).game.ledger?.length ?? 0)
  }
  audit()
  const result = latest(0).game
  await button(desktop, 'Deal again').click()
  await until(() => latest(1).round === 2 && latest(0).round === 2, 'same room rematch')
  assert.deepEqual(
    latest(1).players.map((p) => p.session),
    result.seats.map((s) => s.net),
  )
  assert.equal(latest(1).code, before.code)
  console.log({
    frames: frames.map((f) => f.length),
    swipe,
    tap,
    claim,
    late,
    net: result.seats.map((s) => s.net),
    transfers: result.ledger?.length,
    rematch: true,
  })
  assert(swipe && tap && claim, 'Repeat for a hand with phone draws and a claim')
} catch (e) {
  for (const [i, p] of pages.entries()) await shot(p, 'failure' + i).catch(() => {})
  throw e
} finally {
  await browser.close()
}
