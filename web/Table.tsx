import { useEffect, useRef, useState } from 'react'
import { Application, Container, Sprite, Texture } from 'pixi.js'
import { Avatar } from './art'
import { emotes, signed, tileName, winds, type Room, type Game } from './model'

const glyphs = '東南西北中發白春夏秋冬梅蘭菊竹貓鼠雞蜈'
const cache = new Map<number, HTMLCanvasElement>()
function sprite(n: number) {
  if (cache.has(n)) return cache.get(n)!
  const canvas = document.createElement('canvas')
  canvas.width = 96
  canvas.height = 128
  const c = canvas.getContext('2d')!
  const red = '#bd252e',
    jade = '#00624c',
    blue = '#1a375d'
  c.fillStyle = '#163e41'
  c.fillRect(0, 0, 96, 128)
  c.fillStyle = '#d6aa73'
  c.fillRect(2, 2, 92, 124)
  c.fillStyle = '#fff9dd'
  c.fillRect(2, 2, 92, 115)
  c.textAlign = 'center'
  c.textBaseline = 'middle'
  const rank = (n % 9) + 1
  if (n >= 27 || (n >= 9 && n < 18)) {
    c.font = 'bold 71px serif'
    c.fillStyle = n === 32 || n >= 38 ? jade : n === 31 || n >= 34 ? red : blue
    if (n === 33) {
      c.strokeStyle = blue
      c.lineWidth = 7
      c.strokeRect(17, 18, 62, 81)
    } else if (n >= 27) c.fillText(glyphs[n - 27], 48, 64)
    else {
      c.font = 'bold 54px serif'
      c.fillText('一二三四五六七八九'[rank - 1], 48, 39)
      c.fillStyle = red
      c.fillText('萬', 48, 91)
    }
  } else {
    // Key positions in the traditional 3 x 3 pip grid.
    const pattern = ['4', '17', '048', '0268', '02468', '023568', '0123568', '01235678', '012345678'][
      rank - 1
    ]
    for (const key of pattern) {
      const i = +key,
        x = 48 + ((i % 3) - 1) * (rank < 7 ? 22 : 26),
        y = 59 + (Math.floor(i / 3) - 1) * 33
      const col = i === 4 || (rank === 7 && i <= 2) ? red : i % 2 === 0 && i > 3 ? blue : jade
      c.fillStyle = col
      if (n >= 18) {
        const r = rank === 1 ? 32 : 12
        c.beginPath()
        c.arc(x, y, r, 0, Math.PI * 2)
        c.fill()
        c.strokeStyle = '#fff4c9'
        c.lineWidth = 3
        c.beginPath()
        c.arc(x, y, r * 0.58, 0, Math.PI * 2)
        c.stroke()
      } else {
        const h = rank === 1 ? 60 : 26
        c.fillRect(x - 6, y - h / 2, 12, h)
        for (const off of [-h / 2, 0, h / 2 - 3]) c.fillRect(x - 10, y + off, 20, 4)
      }
    }
  }
  if (n < 27) {
    c.fillStyle = '#fff9dd'
    c.fillRect(3, 3, 24, 27)
    c.fillStyle = n < 9 ? jade : n < 18 ? red : blue
    c.font = '900 30px Arial'
    c.fillText(String(rank), 15, 18)
  }
  cache.set(n, canvas)
  return canvas
}
const sources: string[] = []
export function Tile({ n }: { n: number }) {
  const src = (sources[n] ??= sprite(n).toDataURL())
  return <img className="tile" alt={tileName(n)} draggable={false} src={src} />
}

function paint(app: Application, g: Game, inspect: (seat: number) => void) {
  app.stage.removeChildren().forEach((c) => c.destroy({ children: true }))
  const rowH = app.screen.height / 4,
    w = app.screen.width
  g.seats.forEach((seat, i) => {
    const row = new Container()
    app.stage.addChild(row)
    row.y = i * rowH
    row.eventMode = 'static'
    row.cursor = 'pointer'
    row.on('pointertap', () => inspect(i))
    const discards = seat.discards ?? []
    const melds = (seat.melds ?? []).map((m) => m.tiles ?? [])
    const groups = [...melds, seat.bonus ?? []].filter((a) => a.length)
    const extra = groups.reduce((n, a) => n + a.length + 0.3, 0)
    const cols = Math.ceil(Math.max(16, discards.length, extra))
    const size = Math.min(w / cols, (rowH - 4) * 0.375)
    // Keep declarations and bonuses below the discards even as the row fills.
    function add(tile: number, x: number, y: number, lit = false) {
      const s = new Sprite(Texture.from(sprite(tile)))
      s.width = size
      s.height = (size * 4) / 3
      s.x = x
      s.y = y
      if (lit) s.tint = 0xffc255
      row.addChild(s)
    }
    discards.forEach((tile, k) =>
      add(tile, k * size, 2, i === g.from && k === discards.length - 1 && tile === g.last),
    )
    let x = 0
    for (const group of groups) {
      group.forEach((n) => {
        add(n, x, rowH / 2)
        x += size
      })
      x += size * 0.3
    }
  })
  app.render()
}
function Surface({ game, inspect }: { game: Game; inspect: (seat: number) => void }) {
  const ref = useRef<HTMLDivElement>(null)
  const [fallback, setFallback] = useState(false)
  const [app, setApp] = useState<Application>()
  useEffect(() => {
    const host = ref.current!
    const a = new Application()
    let live = true,
      ready = false
    a.init({
      backgroundAlpha: 0,
      resolution: Math.min(2, devicePixelRatio),
      autoDensity: true,
      autoStart: false,
    })
      .then(() => {
        ready = true
        if (!live) a.destroy(true, { children: true })
        else {
          host.appendChild(a.canvas)
          setApp(a)
        }
      })
      .catch(() => setFallback(true))
    return () => {
      live = false
      if (ready) a.destroy(true, { children: true })
    }
  }, [])
  useEffect(() => {
    if (!app) return
    const el = ref.current!
    function update() {
      app!.renderer.resize(el.clientWidth, el.clientHeight)
      paint(app!, game, inspect)
    }
    const observer = new ResizeObserver(update)
    observer.observe(el)
    update()
    return () => observer.disconnect()
  }, [app, game, inspect])
  return (
    <div className="surface" ref={ref} aria-hidden>
      {fallback &&
        game.seats.map((s, i) => (
          <div className="plainRow" onClick={() => inspect(i)} key={i}>
            <div>
              <Tiles list={s.discards} />
            </div>
            <div>
              {s.melds?.map((m, k) => (
                <Tiles key={k} list={m.tiles} />
              ))}
              <Tiles list={s.bonus} />
            </div>
          </div>
        ))}
    </div>
  )
}
export function Tiles({ list }: { list: number[] | null }) {
  return (
    <>
      {list?.map((n, i) => (
        <Tile key={i} n={n} />
      ))}
    </>
  )
}
export function Table({
  room: r,
  game: g,
  inspect,
  reactions,
}: {
  room: Room
  game: Game
  inspect: (n: number) => void
  reactions: Record<number, number>
}) {
  return (
    <section className="table">
      <div className="seats">
        {r.players.map((p, i) => (
          <button
            className={g.turn === i ? 'current' : ''}
            key={i}
            aria-label={'Inspect ' + winds[i] + ' ' + p.name}
            onClick={() => inspect(i)}
          >
            <Avatar look={p.look} />
            <span>
              <b>
                {winds[i][0]} · {i === r.you ? 'You' : p.name}
              </b>
              <small>
                {p.bot ? 'Bot · ' : p.away ? 'Away · ' : ''}
                {signed(g.seats[i].net)} pts
              </small>
            </span>
            {reactions[i] != null && <strong>{emotes[reactions[i]]}</strong>}
          </button>
        ))}
      </div>
      <Surface game={g} inspect={inspect} />
      <div className="last" aria-live="polite">
        <small>{g.phase === 'rob' ? 'Kong' : 'Last discard'}</small>
        {g.last >= 0 ? (
          <>
            <Tile n={g.last} />
            <b>{tileName(g.last)}</b>
            <small>{winds[g.from]}</small>
          </>
        ) : (
          <b>—</b>
        )}
        <small>{g.remaining} left</small>
      </div>
    </section>
  )
}
