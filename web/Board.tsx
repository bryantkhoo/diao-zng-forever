import { useState, useEffect, useRef, useCallback, type PointerEvent } from 'react'
import { BookOpen, ArrowLeftRight, Smile, Volume2, VolumeX, X } from 'lucide-react'
import { Table, Tile, Tiles } from './Table'
import { emotes, winds, order, tileName, type Room, type Game, type Send } from './model'

export function TileSet({ list }: { list: number[] | null }) {
  return (
    <span className="tileSet">
      <Tiles list={list} />
    </span>
  )
}
export function Ledger({ game: g }: { game: Game }) {
  return (
    <section>
      <h3>Ledger</h3>
      {!g.ledger?.length ? (
        <p>No transfers</p>
      ) : (
        <ol>
          {g.ledger.map((t, i) => (
            <li key={i}>
              {winds[t.from]} → {winds[t.to]} · {t.amount} pts <small>{t.reason}</small>
            </li>
          ))}
        </ol>
      )}
    </section>
  )
}
function Clock({ room: r, game: g, skew }: { room: Room; game: Game; skew: number }) {
  const [, tick] = useState(0)
  useEffect(() => {
    const id = setInterval(() => tick((x) => x + 1), 150)
    return () => clearInterval(id)
  }, [])
  const left = r.deadline - Date.now() - skew
  const turn = g.phase === 'turn'
  const sec = (ms: number) => Math.ceil(Math.max(0, ms) / 1000) + 's'
  const who = g.turn === r.you ? 'Your turn' : r.players[g.turn].name
  return (
    <div className="clock">
      <b>{turn ? who : g.phase === 'rob' ? 'Rob Kong' : 'Claim'}</b>
      <time dateTime={new Date(r.deadline).toISOString()}>{sec(left)}</time>
      {turn && <small>Reserve {sec(r.players[g.turn].reserve + Math.min(0, left))}</small>}
    </div>
  )
}
function Reveal({ tile, done }: { tile: number; done: () => void }) {
  const [fraction, set] = useState(0)
  const origin = useRef(0)
  const distance = (e: PointerEvent<HTMLButtonElement>) =>
    (origin.current - e.clientY) / e.currentTarget.clientHeight
  return (
    <button
      className="reveal"
      aria-label="Reveal tile"
      onPointerDown={(e) => {
        origin.current = e.clientY
        e.currentTarget.setPointerCapture(e.pointerId)
      }}
      onPointerMove={(e) => {
        if (e.currentTarget.hasPointerCapture(e.pointerId)) set(Math.max(0, Math.min(1, distance(e))))
      }}
      onPointerUp={(e) => {
        const d = distance(e)
        if (d > 0.75 || Math.abs(d) < 0.08) done()
        else set(0)
      }}
      onPointerCancel={() => set(0)}
      onClick={(e) => {
        if (e.detail === 0) done()
      }}
    >
      <Tile n={tile} />
      <span style={{ transform: 'translateY(-' + fraction * 100 + '%)' }}>
        ↑<small>Reveal</small>
      </span>
    </button>
  )
}

type Props = { room: Room; game: Game; send: Send; skew: number; reactions: Record<number, number> }
export function Board({ room: r, game: g, send, skew, reactions }: Props) {
  const [auto, setAuto] = useState(true)
  const [manual, setManual] = useState<number[]>([])
  const [side, setSide] = useState<'left' | 'right'>('right')
  const [panel, setPanel] = useState<number | 'ledger' | 'emotes' | null>(null)
  const inspect = useCallback((i: number) => setPanel(i), [])
  const [selected, select] = useState(-1)
  const [seen, reveal] = useState(-1)
  const [drag, setDrag] = useState<{ x: number; y: number; i: number }>()
  const start = useRef<{ x: number; y: number; decision: number } | null>(null)
  const [sound, setSound] = useState(true)
  const audio = useRef<AudioContext | null>(null)
  useEffect(() => {
    function unlock() {
      if (window.AudioContext && !audio.current) audio.current = new AudioContext()
      audio.current?.resume()
    }
    window.addEventListener('pointerdown', unlock)
    return () => {
      window.removeEventListener('pointerdown', unlock)
      audio.current?.close()
    }
  }, [])
  useEffect(() => {
    select(-1)
    setPanel(null)
    setDrag(undefined)
    const ctx = audio.current
    if (!sound || !ctx) return
    for (const offset of [0, 0.027]) {
      const at = ctx.currentTime + offset
      const o = ctx.createOscillator(),
        gain = ctx.createGain()
      o.type = 'triangle'
      o.frequency.setValueAtTime(offset ? 1320 : 915, at)
      gain.gain.setValueAtTime(0.085, at)
      gain.gain.exponentialRampToValueAtTime(0.0001, at + 0.045)
      o.connect(gain).connect(ctx.destination)
      o.start(at)
      o.stop(at + 0.05)
    }
  }, [r.decision])
  const choices = g.choices ?? []
  const me = r.players[r.you]
  const play = (choice: number) => {
    if (choice < 0 || me.away) return
    send({ type: 'play', decision: r.decision, choice })
    navigator.vibrate?.(12)
  }
  const hidden =
    g.drawn >= 0 && seen !== r.decision && g.phase === 'turn' && g.turn === r.you && !me.away
  const ids = order(g.hand, manual, auto).filter((i) => !hidden || i !== g.drawn)
  const discard = (i: number) => choices.findIndex((c) => c.kind === 'discard' && c.tile === i)
  const yourTurn = choices.some((c) => c.kind === 'discard') && !me.away
  function tap(i: number) {
    if (hidden) return
    if (i === selected && yourTurn) play(discard(i))
    else select(i === selected ? -1 : i)
  }
  function drop(e: PointerEvent<HTMLButtonElement>, i: number) {
    if (start.current?.decision !== r.decision) return
    if (!drag) {
      tap(i)
      return
    }
    setDrag(undefined)
    const target = document.elementFromPoint(e.clientX, e.clientY)
    if (target?.closest('.table') && yourTurn && !hidden) {
      play(discard(i))
      return
    }
    const dest = target?.closest<HTMLElement>('[data-index]')?.dataset.index
    if (dest != null && +dest !== i && !hidden) {
      const moved = [...ids]
      moved.splice(ids.indexOf(i), 1)
      moved.splice(ids.indexOf(+dest), 0, i)
      setManual(moved.map((j) => g.hand[j]))
      setAuto(false)
    }
  }
  const inspectSeat = typeof panel === 'number' ? g.seats[panel] : null
  const draw = hidden ? (
    <Reveal key={r.decision} tile={g.hand[g.drawn]} done={() => reveal(r.decision)} />
  ) : null
  return (
    <main className="play">
      <header>
        <Clock room={r} game={g} skew={skew} />
        <button onClick={() => send({ type: 'away', away: !me.away })}>
          {me.away ? 'Return' : 'Away'}
        </button>
        <button aria-label="Ledger" onClick={() => setPanel('ledger')}>
          <BookOpen />
          <span>Ledger</span>
        </button>
        <button aria-label="Emotes" onClick={() => setPanel('emotes')}>
          <Smile />
        </button>
        <button aria-label="Sound" aria-pressed={sound} onClick={() => setSound(!sound)}>
          {sound ? <Volume2 /> : <VolumeX />}
        </button>
      </header>
      <Table room={r} game={g} inspect={inspect} reactions={reactions} />
      <div className="actions">
        {me.away ? (
          <b>A bot is playing for you</b>
        ) : (
          <>
            {choices.map((a, i) =>
              a.kind === 'discard' || hidden ? null : (
                <button
                  key={i}
                  data-choice={i}
                  className={a.kind === 'pass' ? '' : 'primary'}
                  onClick={() => play(i)}
                >
                  {a.kind === 'added' ? 'Add Kong' : a.kind === 'concealed' ? 'Kong' : a.kind}
                  <Tiles list={a.tiles} />
                </button>
              ),
            )}
            {hidden ? (
              <b>Tap or slide up to reveal</b>
            ) : yourTurn && selected >= 0 ? (
              <button
                className="primary"
                data-choice={discard(selected)}
                onClick={() => play(discard(selected))}
              >
                Discard {tileName(g.hand[selected])}
              </button>
            ) : yourTurn ? (
              <small>Select a tile or drag to discard</small>
            ) : (
              !choices.length && (
                <small>{selected >= 0 ? tileName(g.hand[selected]) : 'Your rack'}</small>
              )
            )}
          </>
        )}
      </div>
      <footer>
        <div className="rack">
          {side === 'left' && draw}
          {ids.map((i) => (
            <button
              key={i}
              data-index={i}
              aria-label={tileName(g.hand[i])}
              aria-pressed={selected === i}
              className={i === g.drawn ? 'drawn' : ''}
              onClick={(e) => {
                if (e.detail === 0) tap(i)
              }}
              onPointerDown={(e) => {
                start.current = { x: e.clientX, y: e.clientY, decision: r.decision }
                e.currentTarget.setPointerCapture(e.pointerId)
              }}
              onPointerMove={(e) => {
                const s = start.current
                if (
                  !hidden &&
                  s &&
                  s.decision === r.decision &&
                  e.currentTarget.hasPointerCapture(e.pointerId) &&
                  Math.hypot(s.x - e.clientX, s.y - e.clientY) > 7
                ) {
                  setDrag({ i, x: e.clientX, y: e.clientY })
                }
              }}
              onPointerUp={(e) => drop(e, i)}
              onPointerCancel={() => setDrag(undefined)}
            >
              <Tile n={g.hand[i]} />
            </button>
          ))}
          {side === 'right' && draw}
        </div>
        <div className="tools">
          <button
            aria-pressed={auto}
            onClick={() => {
              setManual(ids.map((i) => g.hand[i]))
              setAuto(!auto)
            }}
          >
            Sort
          </button>
          <button
            aria-label="Switch reveal side"
            onClick={() => setSide(side === 'left' ? 'right' : 'left')}
          >
            <ArrowLeftRight />
            {side[0].toUpperCase()}
          </button>
        </div>
      </footer>
      {drag && (
        <div className="drag" style={{ left: drag.x, top: drag.y }}>
          <Tile n={g.hand[drag.i]} />
        </div>
      )}
      {panel != null && (
        <div className="veil" onClick={() => setPanel(null)}>
          <section className="panel" role="dialog" onClick={(e) => e.stopPropagation()}>
            <button className="close" aria-label="Close" onClick={() => setPanel(null)}>
              <X />
            </button>
            {panel === 'ledger' ? (
              <Ledger game={g} />
            ) : panel === 'emotes' ? (
              <>
                <h3>Reactions</h3>
                {emotes.map((msg, i) => (
                  <button
                    key={msg}
                    onClick={() => {
                      send({ type: 'emote', look: i })
                      setPanel(null)
                    }}
                  >
                    {msg}
                  </button>
                ))}
              </>
            ) : inspectSeat && typeof panel === 'number' ? (
              <>
                <h3>
                  {winds[panel]} · {r.players[panel].name}
                </h3>
                <p>Discards</p>
                <TileSet list={inspectSeat.discards} />
                <p>Exposed sets</p>
                {inspectSeat.melds?.map((m, i) => (
                  <TileSet key={i} list={m.tiles} />
                ))}
                <p>Bonuses</p>
                <TileSet list={inspectSeat.bonus} />
                {inspectSeat.bonus?.map(tileName).join(', ')}
              </>
            ) : null}
          </section>
        </div>
      )}
    </main>
  )
}
