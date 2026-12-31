export type Settings = {
  min: number
  cap: number
  stake: number
  split: boolean
  flowers: boolean
  animals: boolean
  instant: boolean
}
export type Player = {
  name: string
  look: number
  bot: boolean
  away: boolean
  reserve: number
  session: number
}
export type Action = { kind: string; tile: number; tiles: number[] | null }
export type Seat = {
  count: number
  net: number
  discards: number[] | null
  bonus: number[] | null
  melds: Action[] | null
}
export type Game = {
  phase: 'turn' | 'claim' | 'rob' | 'end'
  turn: number
  remaining: number
  last: number
  from: number
  drawn: number
  hand: number[]
  choices: Action[] | null
  seats: Seat[]
  ledger: { from: number; to: number; amount: number; reason: string }[] | null
  winners: { seat: number; tai: number; breakdown: string[] | null; hand: number[] | null }[] | null
}
export type Room = {
  code: string
  token: string
  you: number
  players: Player[]
  result: Player[] | null
  host: number
  settings: Settings
  game: Game | null
  decision: number
  deadline: number
  now: number
  round: number
}
export type Send = (event: object) => void
export const winds = ['East', 'South', 'West', 'North']
export const signed = (n: number) => (n > 0 ? '+' + n : String(n))
export const looks = ['Auntie', 'Uncle', 'Jo', 'Kit', 'Cap']
export const emotes = ['Shiok!', 'Wah!', 'Aiyo!', 'Good luck!']

const honours = [
  'East',
  'South',
  'West',
  'North',
  'Red dragon',
  'Green dragon',
  'White dragon',
  'Spring',
  'Summer',
  'Autumn',
  'Winter',
  'Plum',
  'Orchid',
  'Chrysanthemum',
  'Bamboo flower',
  'Cat',
  'Rat',
  'Rooster',
  'Centipede',
]
export function tileName(n: number) {
  return n >= 27
    ? honours[n - 27]
    : (n % 9) + 1 + ' ' + ['Bamboo', 'Characters', 'Dots'][Math.floor(n / 9)]
}

// A local rack order tracks copies by kind. Server indices always follow deal order.
export function order(hand: number[], prior: number[], auto: boolean) {
  const left = hand.map((_, i) => i)
  if (auto) return left.sort((a, b) => hand[a] - hand[b])
  const result: number[] = []
  for (const tile of prior) {
    const j = left.findIndex((i) => hand[i] === tile)
    if (j >= 0) result.push(...left.splice(j, 1))
  }
  return result.concat(left)
}
