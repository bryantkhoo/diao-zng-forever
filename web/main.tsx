import { useState, useEffect, useRef } from 'react'
import { createRoot } from 'react-dom/client'
import { Copy, RotateCw, Users, Link2 } from 'lucide-react'
import '@fontsource/pixelify-sans/latin-700.css'
import '@fontsource/nunito-sans/latin-700.css'
import './style.css'
import { looks, winds, signed, type Room, type Send, type Settings } from './model'
import { Avatar, Flat } from './art'
import { Board, Ledger, TileSet } from './Board'

const codeFromURL = () => new URLSearchParams(location.search).get('room') ?? ''

function Welcome({ enter, busy }: { enter: Send; busy: boolean }) {
  const [code, setCode] = useState(codeFromURL)
  const [join, setJoin] = useState(!!code)
  const [look, setLook] = useState(4)
  const [seat, setSeat] = useState(0)
  const [name, setName] = useState('')
  return (
    <main className="home">
      <Flat />
      <section className="panel">
        <h1>
          Diao Zng <em>Forever</em>
        </h1>
        <div className="subtitle">Singapore Mahjong</div>
        <form
          onSubmit={(e) => {
            e.preventDefault()
            enter({
              type: join ? 'join' : 'create',
              code: join ? code.trim() : undefined,
              name: name.trim(),
              look,
              seat,
            })
          }}
        >
          <div className="tabs">
            <button type="button" aria-pressed={!join} onClick={() => setJoin(false)}>
              <Users /> Create
            </button>
            <button type="button" aria-pressed={join} onClick={() => setJoin(true)}>
              <Link2 /> Join
            </button>
          </div>
          {join && (
            <label>
              Room code
              <input
                name="code"
                required
                value={code}
                autoComplete="off"
                maxLength={16}
                onChange={(e) => setCode(e.target.value.toUpperCase())}
              />
            </label>
          )}
          <label>
            Display name
            <input
              name="name"
              maxLength={15}
              required
              autoComplete="nickname"
              placeholder="Your name"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </label>
          <fieldset>
            <legend>Pick a look</legend>
            {looks.map((label, i) => (
              <button
                type="button"
                key={label}
                aria-label={label}
                aria-pressed={look === i}
                onClick={() => setLook(i)}
              >
                <Avatar look={i} />
              </button>
            ))}
          </fieldset>
          <label>
            Preferred seat
            <select value={seat} onChange={(e) => setSeat(+e.target.value)}>
              {winds.map((w, i) => (
                <option value={i} key={i}>
                  {w}
                </option>
              ))}
            </select>
          </label>
          <button className="primary" disabled={busy || !name.trim() || (join && !code.trim())}>
            {join ? 'Join room' : 'Create room'}
          </button>
        </form>
      </section>
      <div className="location">✦ &nbsp; HDB flat · Dusk</div>
    </main>
  )
}
function Rules({ r, send }: { r: Room; send: Send }) {
  function choice(key: keyof Settings, label: string, values?: number[]) {
    const v = r.settings[key]
    return (
      <label key={key}>
        {label}
        <select
          disabled={r.host !== r.you}
          value={Number(v)}
          onChange={(e) => {
            const value = +e.target.value
            send({
              type: 'settings',
              field: key,
              settings: { ...r.settings, [key]: values ? value : !!value },
            })
          }}
        >
          {values ? (
            values.map((n) => (
              <option key={n} value={n}>
                {n || 'Uncapped'}
              </option>
            ))
          ) : (
            <>
              <option value={0}>{key === 'split' ? 'Shooter' : 'Off'}</option>
              <option value={1}>{key === 'split' ? 'Split' : 'On'}</option>
            </>
          )}
        </select>
      </label>
    )
  }
  return (
    <section className="rules">
      <h3>House rules</h3>
      {choice('min', 'Min tai', [1, 2, 3])}
      {choice('cap', 'Tai cap', [5, 6, 8, 0])}
      {choice('stake', 'Stake', [1, 2, 5])}
      {choice('split', 'Discard')}
      {choice('flowers', 'Flowers')}
      {choice('animals', 'Animals')}
      {choice('instant', 'Instant pay')}
      <small>15s turn · 60s reserve · 5s claim</small>
    </section>
  )
}
function Lounge({ room: r, send }: { room: Room; send: Send }) {
  const g = r.game
  const finished = r.result ?? r.players
  const [copy, setCopy] = useState('')
  async function invite() {
    try {
      await navigator.clipboard.writeText(location.href)
      setCopy('Copied!')
    } catch {
      setCopy(location.href)
    }
  }
  return (
    <main className="home lounge">
      <Flat players={r.players} />
      <section className="panel" key={g ? 'result' : 'lobby'}>
        <h2>{g ? 'Hand ' + r.round : 'HDB flat · Dusk'}</h2>
        {g ? (
          <div className="results">
            {!g.winners?.length && <h3>Wall exhausted · Draw</h3>}
            {g.winners?.map((w) => (
              <article key={w.seat}>
                <h3>
                  {finished[w.seat].name} wins · {w.tai} tai
                </h3>
                <TileSet list={w.hand} />
                {g.seats[w.seat].melds?.map((m, i) => (
                  <TileSet key={i} list={m.tiles} />
                ))}
                <p>{w.breakdown?.join(' · ')}</p>
              </article>
            ))}
            <table>
              <thead>
                <tr>
                  <th>Seat</th>
                  <th>Hand</th>
                  <th>Session</th>
                </tr>
              </thead>
              <tbody>
                {g.seats.map((s, i) => (
                  <tr key={i}>
                    <td>
                      {winds[i]} · {finished[i].name}
                    </td>
                    <td>{signed(s.net)}</td>
                    <td>{signed(finished[i].session)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
            <Ledger game={g} />
          </div>
        ) : (
          <>
            <div className="copy">
              <b>{r.code}</b>
              <button onClick={invite}>
                <Copy />
                Copy link
              </button>
            </div>
            {copy && <small>{copy}</small>}
            <div className="roster">
              {r.players.map((p, i) => (
                <div key={i}>
                  <Avatar look={p.look} />
                  <span>
                    {winds[i]} · {p.name}
                    <small>
                      {p.bot ? 'Bot' : r.host === i ? 'Host' : 'Guest'}
                      {i === r.you ? ' · You' : ''}
                    </small>
                  </span>
                </div>
              ))}
            </div>
          </>
        )}
        <Rules r={r} send={send} />
        <button
          className="primary"
          disabled={r.host !== r.you}
          onClick={() => send({ type: 'deal', decision: r.decision })}
        >
          {r.host !== r.you ? 'Waiting for host' : g ? 'Deal again' : 'Deal hand'}
        </button>
      </section>
    </main>
  )
}

function App() {
  const [room, setRoom] = useState<Room>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [reactions, setReactions] = useState<Record<number, number>>({})
  const socket = useRef<WebSocket | null>(null)
  const skew = useRef(0)
  const timers = useRef<number[]>([])
  function send(msg: object) {
    if (socket.current?.readyState === WebSocket.OPEN) socket.current.send(JSON.stringify(msg))
  }
  function connect(first: object) {
    setError('')
    setBusy(true)
    const ws = new WebSocket(
      (location.protocol === 'https:' ? 'wss://' : 'ws://') + location.host + '/ws',
    )
    socket.current = ws
    let seated = false
    ws.onopen = () => ws.send(JSON.stringify(first))
    ws.onmessage = (event) => {
      const msg = JSON.parse(event.data)
      if (msg.error) {
        setError(msg.error)
        window.setTimeout(() => setError(''), 3000)
        if (!seated) {
          setBusy(false)
          ws.onclose = null
          ws.close()
          setRoom(undefined)
          if ('token' in first) sessionStorage.removeItem('seat:' + codeFromURL())
        }
        return
      }
      if (msg.emote != null) {
        const seat = msg.seat
        setReactions((x) => ({ ...x, [seat]: msg.emote }))
        clearTimeout(timers.current[seat])
        timers.current[seat] = window.setTimeout(
          () =>
            setReactions((x) => {
              const y = { ...x }
              delete y[seat]
              return y
            }),
          1700,
        )
        return
      }
      const r: Room = msg
      seated = true
      skew.current = r.now - Date.now()
      sessionStorage.setItem('seat:' + r.code, r.token)
      history.replaceState(null, '', '/?room=' + encodeURIComponent(r.code))
      setBusy(false)
      setError('')
      setRoom(r)
    }
    ws.onclose = (event) => {
      if (event.code === 1008) {
        sessionStorage.removeItem('seat:' + codeFromURL())
        setBusy(false)
        setRoom(undefined)
        setError('Your seat moved to another tab.')
        window.setTimeout(() => setError(''), 4000)
        return
      }
      const code = codeFromURL(),
        token = sessionStorage.getItem('seat:' + code)
      if (token) {
        setBusy(true)
        window.setTimeout(() => connect({ type: 'join', code, token }), 1100)
      } else {
        setBusy(false)
        setError('Could not connect. Try again.')
      }
    }
  }
  useEffect(() => {
    const code = codeFromURL(),
      token = sessionStorage.getItem('seat:' + code)
    if (token) connect({ type: 'join', code, token })
  }, [])
  return (
    <>
      {!room ? (
        <Welcome enter={connect} busy={busy} />
      ) : room.game && room.game.phase !== 'end' ? (
        <Board
          key={room.round}
          room={room}
          game={room.game}
          send={send}
          reactions={reactions}
          skew={skew.current}
        />
      ) : (
        <Lounge room={room} send={send} />
      )}
      {(error || busy) && (
        <div className="status" role="status">
          {error || 'Connecting…'}
        </div>
      )}
      <div className="rotate">
        <RotateCw />
        Rotate to landscape<small>Your seat stays yours. The clock keeps running.</small>
      </div>
    </>
  )
}
createRoot(document.getElementById('root')!).render(<App />)
