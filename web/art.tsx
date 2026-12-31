import { useEffect, useRef } from 'react'
import type { Player } from './model'

const ink = '#2b1d39',
  wood = '#8f4142',
  sun = '#ffca75',
  cream = '#fff2be'
type Brush = CanvasRenderingContext2D
function pens(ctx: Brush) {
  const box = (x: number, y: number, w: number, h: number, c: string) => {
    ctx.fillStyle = c
    ctx.fillRect(Math.round(x), Math.round(y), Math.round(w), Math.round(h))
  }
  function line(x: number, y: number, X: number, Y: number, col: string, size = 1) {
    const n = Math.max(Math.abs(X - x), Math.abs(Y - y), 1)
    for (let i = 0; i <= n; i++) box(x + ((X - x) * i) / n, y + ((Y - y) * i) / n, size, size, col)
  }
  function diamond(x: number, y: number, r: number, c: string) {
    for (let dy = -r / 2; dy <= r / 2; dy++) {
      const dx = r - 2 * Math.abs(dy)
      box(x - dx, y + dy, 2 * dx + 1, 1, c)
    }
  }
  return { box, line, diamond }
}
function face(ctx: Brush, look: number) {
  const { box: b, line: l } = pens(ctx)
  const skin = ['#ffb379', '#d68761', '#ffd095', '#a9614a', '#f6a567'][look]
  const cloth = ['#e85257', '#4a9ca9', '#ffb243', '#8982cf', '#35bd9f'][look]
  b(3, 23, 24, 9, ink)
  b(6, 21, 18, 3, ink)
  b(5, 25, 20, 7, cloth)
  b(11, 22, 8, 4, skin)
  b(13, 26, 4, 2, skin)
  b(15, 29, 1, 3, ink)
  for (const x of [6, 21]) b(x, 27, 2, 2, cream)
  b(3, 7, 24, 12, ink)
  b(1, 12, 28, 5, ink)
  b(6, 17, 18, 5, ink)
  b(9, 22, 12, 2, ink)
  b(8, 2, 14, 7, ink)
  b(5, 4, 20, 5, ink)
  b(3, 13, 24, 3, skin)
  b(6, 9, 18, 9, skin)
  b(8, 18, 14, 3, skin)
  b(11, 21, 8, 1, skin)
  for (const x of [10, 18]) {
    b(x, 12, 2, 4, ink)
    b(x - 2, 16, 3, 1, '#e3665a')
  }
  b(13, 18, 4, 1, ink)
  if (look === 0) {
    for (const x of [2, 21, 12]) {
      b(x, 3, 7, 7, ink)
      b(x + 1, 1, 5, 3, ink)
      b(x + 1, 4, 4, 2, '#755069')
    }
    for (const x of [6, 17]) {
      b(x, 11, 7, 1, ink)
      b(x, 12, 1, 4, ink)
      b(x, 16, 7, 1, ink)
      b(x + 7, 11, 1, 5, ink)
      b(x + 1, 12, 2, 1, cream)
    }
    b(14, 12, 3, 1, ink)
    b(3, 17, 2, 3, sun)
    b(25, 17, 2, 3, sun)
  } else if (look === 1) {
    b(7, 7, 16, 4, skin)
    b(9, 5, 12, 2, skin)
    b(5, 9, 2, 4, '#aaa2ad')
    b(23, 9, 2, 4, '#aaa2ad')
    b(11, 17, 8, 2, ink)
    b(9, 10, 4, 1, ink)
    b(17, 10, 4, 1, ink)
  } else if (look === 2) {
    b(2, 17, 5, 6, ink)
    b(23, 17, 5, 6, ink)
    b(5, 8, 20, 3, ink)
    b(19, 7, 7, 2, cloth)
    b(7, 5, 8, 1, '#735269')
    b(10, 4, 6, 1, '#735269')
    b(13, 19, 4, 1, '#b84245')
  } else if (look === 4) {
    b(5, 2, 20, 6, cloth)
    b(8, 0, 14, 2, cloth)
    b(7, 8, 21, 2, ink)
    b(6, 7, 23, 2, '#ffdf88')
    b(13, 3, 4, 3, cream)
    b(11, 18, 8, 1, ink)
    b(13, 19, 4, 1, '#dd634d')
  } else {
    for (let i = 0; i < 4; i++) l(6 + i, 11, 18 + i, 3, ink, 2)
    b(4, 6, 14, 3, ink)
    b(7, 3, 9, 2, '#705264')
    b(5, 7, 4, 1, '#705264')
    b(7, 9, 7, 1, ink)
    b(16, 9, 7, 1, ink)
    b(11, 16, 2, 1, cream)
  }
}
export function Avatar({ look }: { look: number }) {
  const ref = useRef<HTMLCanvasElement>(null)
  useEffect(() => {
    const ctx = ref.current!.getContext('2d')!
    ctx.clearRect(0, 0, 30, 32)
    face(ctx, look)
  }, [look])
  return <canvas aria-hidden ref={ref} width="30" height="32" className="avatar" />
}

// Draw on an integer grid to keep the room crisp when scaled.
function flat(ctx: Brush, players?: Player[]) {
  const { box: b, line: l, diamond: d } = pens(ctx)
  b(0, 0, 400, 232, '#bd6558')
  for (let i = 0; i < 6; i++)
    b(0, 16 * i, 400, 16, ['#664577', '#945179', '#cb6474', '#e98067', '#ffa45e', '#ffce73'][i])
  b(0, 95, 400, 160, '#e59364')
  // Sunset, distant blocks and laundry poles
  for (let y = -16; y <= 16; y++) {
    const w = Math.round(Math.sqrt(256 - y * y))
    b(227 - w, 51 + y, w * 2, 1, '#ffe998')
  }
  for (let i = 0; i < 14; i++) {
    const x = (i * 87) % 400,
      y = 21 + ((i * 13) % 40)
    b(x, y, 21, 1, '#ffb46e')
    b(x + 5, y - 1, 11, 1, '#ffb46e')
  }
  for (let i = 0; i < 11; i++) {
    const x = i * 38,
      y = 48 + ((i * 19) % 29)
    b(x, y, 37, 52, '#975273')
    b(x + 26, y, 11, 54, '#744268')
    b(x + 4, y - 4, 12, 5, '#975273')
    b(x + 7, y - 8, 1, 6, ink)
    b(x + 4, y - 8, 7, 1, ink)
    for (let j = y + 3; j < 100; j += 7) {
      b(x, j - 2, 26, 1, '#ff9b66')
      for (let k = 1; k < 36; k += 5) b(x + k, j, 3, 3, (j * k) % 5 < 2 ? '#ffc76b' : '#55385e')
    }
  }
  // Plaster walls, window with sliding grille and teal curtains
  b(0, 0, 121, 126, '#a75458')
  b(310, 0, 90, 126, '#c96b57')
  for (let y = 0; y < 98; y += 3) {
    b(121, y, 3, 3, wood)
    b(307, y, 3, 3, wood)
  }
  b(120, 0, 190, 9, ink)
  b(117, 90, 196, 7, ink)
  b(116, 89, 198, 2, sun)
  b(119, 97, 194, 24, '#ec915d')
  for (let x = 121; x < 311; x += 46) {
    b(x, 7, 4, 82, ink)
    b(x, 7, 1, 82, wood)
  }
  for (let x = 124; x < 305; x += 12) {
    b(x, 64, 1, 25, ink)
    l(x, 64, x + 6, 76, ink)
    l(x + 6, 76, x, 88, ink)
  }
  b(122, 63, 186, 2, ink)
  b(122, 62, 186, 1, sun)
  for (let k = 0; k < 2; k++)
    for (let y = 0; y < 111; y++) {
      const w = Math.round(10 + Math.abs(70 - y) * 0.36),
        x = k ? 315 - w : 114
      b(x, y, w, 1, ink)
      for (let q = 2; q < w - 1; q += 5) b(x + q, y, 3, 1, '#3d6a75')
      b(x, y, 1, 1, sun)
      if (y > 64 && y < 69) b(x, y, w, 1, '#e8944d')
    }
  b(0, 117, 400, 5, '#78394a')
  b(0, 116, 400, 1, sun)
  b(0, 122, 400, 110, '#bd6956')
  for (let x = -192; x < 620; x += 48) {
    l(x, 122, x + 220, 232, '#8d4650')
    l(x, 122, x - 220, 232, '#8d4650')
  }
  for (let x = 136; x <= 287; x += 13) l(x, 122, x - 145, 232, '#df855b', 3)
  // Cabinet and jade radio
  b(326, 77, 74, 56, ink)
  b(329, 82, 71, 47, wood)
  b(325, 76, 75, 3, sun)
  for (let i = 332; i < 400; i += 24) {
    b(i, 84, 22, 42, '#642f42')
    b(i + 2, 86, 18, 38, '#a04b44')
    b(i + 9, 91, 4, 2, sun)
  }
  b(331, 58, 32, 18, ink)
  b(333, 60, 28, 13, '#528a81')
  b(336, 62, 12, 9, ink)
  for (let i = 337; i < 347; i += 3) b(i, 62, 1, 9, '#94506b')
  b(350, 62, 9, 3, sun)
  b(350, 67, 3, 3, ink)
  b(356, 67, 3, 3, ink)
  l(356, 58, 368, 39, ink)
  b(371, 23, 20, 28, wood)
  b(369, 21, 20, 28, cream)
  b(369, 21, 20, 6, '#dc4543')
  b(375, 30, 7, 2, wood)
  b(380, 32, 2, 11, wood)
  b(376, 34, 4, 2, wood)
  // Leafy house plants
  function plant(x: number, y: number) {
    b(x - 8, y - 13, 16, 14, ink)
    b(x - 6, y - 10, 12, 10, '#c84c41')
    b(x - 9, y - 12, 18, 3, '#fa8851')
    for (let i = -2; i <= 2; i++) {
      const a = x + i * 8,
        h = y - 37 + Math.abs(i) * 5
      l(x, y - 14, a, h, '#325053', 2)
      for (let j = 0; j < 10; j++)
        b(a - 3 + Math.round(j * i * 0.4), h - j, Math.min(7, 10 - j), 1, i % 2 ? '#336962' : '#23434c')
      b(a - 1, h - 7, 2, 5, '#7aaa58')
    }
  }
  plant(120, 127)
  plant(373, 146)
  plant(95, 146)
  function stool(x: number, y: number) {
    d(x, y + 15, 18, '#793948')
    for (const a of [-12, 0, 12]) b(x + a, y, 4, a ? 14 : 20, ink)
    d(x, y + 3, 18, ink)
    d(x, y, 18, '#fc9752')
    d(x, y, 14, '#b7493f')
  }
  // Table
  d(238, 179, 104, '#8d4650')
  function person(i: number, x: number, y: number) {
    if (!players) return
    ctx.save()
    ctx.translate(x, y)
    face(ctx, players[i].look)
    ctx.restore()
  }
  stool(184, 129)
  stool(292, 129)
  person(2, 169, 90)
  person(3, 277, 90)
  for (const [x, y] of [
    [160, 152],
    [310, 152],
    [235, 189],
  ]) {
    b(x - 2, y, 11, 34, ink)
    b(x, y, 5, 32, wood)
    b(x, y, 1, 32, '#df7550')
  }
  for (let y = 10; y >= 0; y--) d(238, 147 + y, 88, ink)
  d(238, 151, 88, wood)
  d(238, 147, 88, '#ffb260')
  d(238, 147, 84, ink)
  d(238, 147, 80, '#08635a')
  d(238, 147, 76, '#1b926e')
  d(238, 147, 72, '#18826b')
  for (const s of [-1, 1])
    for (const t of [-1, 1])
      for (let i = 0; i < 13; i++) {
        const x = 238 + s * (5 + i * 3),
          y = 147 + t * (26 - i * 1.5)
        b(x - 2, y - 5, 4, 6, ink)
        b(x - 2, y - 5, 3, 5, cream)
        b(x - 2, y - 5, 3, 2, '#7ad6b8')
      }
  for (let i = 0; i < 9; i++) {
    const x = 223 + (i % 3) * 7 + Math.floor(i / 3) * 5,
      y = 145 + (i % 3) * 3 - Math.floor(i / 3) * 3
    b(x, y, 5, 5, ink)
    b(x, y, 5, 4, cream)
    b(x + 2, y + 1, 1, 2, i % 2 ? '#db3a3a' : '#206b56')
  }
  // Kopi glass, handle and spoon
  b(299, 139, 6, 8, ink)
  b(300, 140, 4, 6, cream)
  b(291, 135, 10, 15, cream)
  b(292, 137, 8, 11, wood)
  b(292, 138, 8, 7, ink)
  b(293, 138, 1, 9, '#faa473')
  l(296, 139, 299, 130, cream)
  stool(184, 186)
  stool(292, 186)
  person(1, 169, 158)
  person(0, 277, 158)
  plant(344, 209)
  plant(130, 227)
  // Hanging pendant lights
  for (const x of [163, 274]) {
    b(x, 0, 2, 28, ink)
    b(x - 3, 26, 8, 5, wood)
    for (let i = 0; i < 8; i++) b(x - i - 2, 29 + i, 6 + i * 2, 1, '#c64843')
    b(x - 10, 36, 22, 2, ink)
    b(x - 8, 38, 18, 2, sun)
    b(x - 3, 40, 8, 3, cream)
  }
}
export function Flat({ players }: { players?: Player[] }) {
  const ref = useRef<HTMLCanvasElement>(null)
  useEffect(() => {
    flat(ref.current!.getContext('2d')!, players)
  }, [players])
  return <canvas className="flat" ref={ref} width="400" height="232" aria-hidden />
}
