# Diao Zng Forever

**Social Singapore Mahjong · Product specification v0.2**

A friend drops a link in the group chat. Two of you sit down, two regulars fill the empty seats and the tiles start moving. You can see a friend's reaction to your discard and check exactly why you paid them at the end. You can play another hand without sending another link.

The [first playable milestone](#bootstrap-handoff) tests that experience on two devices. The wider product supports one to four friends at a private table. The detailed [house rules](#house-settings) below govern Singapore Mahjong. Passages marked **Provisional** supply concrete defaults for this draft. Examples use the default settings unless stated otherwise.

## Take a seat

1. Create a private room in a desktop, tablet or mobile browser. Share a link or room code. Guests enter a display name and choose their own appearance without installing anything or creating an account.
2. Give each human a distinct seat. If two people request the same seat, offer the other player a remaining seat. Friends can look alike. Fill vacancies with bots from the original cast, including the auntie. Their appearances and personalities are defaults for bots only.
3. The host selects the setting and house rules. Show the effective rules to everyone before dealing and lock them for the hand. A returning player can reclaim their own seat. The shared invite alone never grants control of an occupied seat.
4. Show whose turn it is, the deadline, discards, exposed sets, bonuses, legal actions and payments. Send each player only their own concealed tiles and private choices. Keep the wall order and other concealed hands off their device.
5. On a win or exhausted wall, show the result, winning tiles where applicable, tai breakdown and each seat's net change. Link each transfer to the event and rule that caused it. Chips represent virtual points only. Start the next hand in the same room with fresh balances. Track session results separately for friendly comparisons.

## Around the table

Use original 2D pixel art. Start in a lived-in HDB flat at dusk. A turning fan, light through the gate and a glass of kopi can make it feel familiar. Use a wide isometric view while waiting and between hands. During play, hold a stable, elevated view with straight discard rows, expressive friends around the edges and a separate rack within reach. Prioritise tile readability whenever space is tight.

Play in landscape only. In portrait, prompt the player to rotate. Keep their seat and the server clock running. On a small landscape phone, players must be able to distinguish adjacent tiles, inspect meld choices and reach actions without hover. Reactions and camera transitions must never cover decisions, shift tap targets or shorten a claim window.

Tap to select and confirm a discard, or drag a tile onto the table. Allow manual rearrangement and optional auto-sort. After the player chooses a legal meld, arrange it automatically. Let players tap to reveal a draw immediately or slowly slide upwards with either thumb on their preferred side. Reveal the face in proportion to the swipe. The reveal stays private and never pauses the clock or changes the draw. Use tile clacks and subtle haptics where supported.

### Beyond the first hand

- Let players customise skin tone, hair, features, clothing, accessories, idle movements, reactions and signature emotes. Personalities are cosmetic. Reactions must never give away private information. Start with emotes for communication. Voice chat can come later.
- Give regular bots distinct styles, from eager Pong claims to defensive play. Every bot, including a temporary substitute, gets only the information available to that seat.
- Add host-selectable settings such as a kopitiam after hours, a Peranakan shophouse in the rain and a rooftop at night. Keep the same table layout. Give ambience, tile effects, original adaptive music and character voices independent volume controls. Select voiced calls independently of appearance.
- Keep invitations simple. Persistent identities, shared rooms and decorations, group history, leaderboards, public ranking and native apps can wait. Evaluate Capacitor when native packaging is needed.

## Timed decisions

Show the server deadline. Default to 15 seconds per turn, then draw automatically from a personal 60-second reserve for the hand. Show the remaining reserve. Give eligible opponents 5 seconds to claim or pass, without spending the reserve. Resolve once all eligible seats answer or the window closes. Apply the priority and triple-win rules below regardless of response order.

When the turn and reserve expire, discard the drawn playable tile. After two consecutive missed turns a bot plays for that seat. Choosing **Away** gives a bot control immediately. On return, resume at the next available decision. A disconnect keeps the same clock and seat. Never accept both a bot and a human action for one decision.

**Provisional timing details.** An expired claim counts as a pass, including 过胡 when a legal win was available. Claim passes do not count as missed turns. A completed human turn resets the missed-turn count. When there is no drawn tile, as after a Chow or Pong or on East's opening turn, discard the last legal tile in server deal order. Ignore local rack sorting. A replacement draw uses the final playable replacement. Automatic wins resolve before any discard.

## Bootstrap handoff

The first runnable journey is a private hand between two guests on separate devices and two fair bots in the HDB room. Use a desktop browser and a landscape phone. A guest joins by link, both see the default settings, the host deals and the four seats play to settlement or a draw. Either guest can inspect the ledger. Keep the room available for a rematch. Include timed turns, reconnect and both reveal gestures. Start with simple guest appearances and legal bot play. Extra venues, a full avatar editor, advanced personalities, audio production and another playable variant can follow.

### Engineering decisions

- Use TypeScript with React for rooms, settings and results, PixiJS for the table and gestures, and WebSockets for commands and seat-specific updates. The server supplies legal choices.
- Build a modular Go monolith. One goroutine per active room serialises commands, timeouts and changes of control. Keep the deterministic rules package independent of clocks, networking and storage. Supply explicit inputs for time and randomness. Isolate tile composition, legal moves, win evaluation, scoring, settlement and round progression by variant. Implement Singapore first.
- Keep live state in memory. Persist the initial wall order, locked settings, ruleset version and every accepted game action in PostgreSQL before acknowledging it. Include bot actions, claim responses, deadlines, reserve usage and control changes needed for recovery. Keep ordered action IDs and periodic snapshots. Restore the latest snapshot and replay subsequent actions, or replay from the start. Process elapsed deadlines once. Retries must never pay twice. Restrict full replay data to the server.

### Evidence before wider autonomy

1. Run the [worked examples](#examples-players-can-check) as independent acceptance fixtures with explicit expected results. Simulate seeded games and check all 148 tiles are accounted for, actions are legal, transfers sum to zero and replay reproduces the outcome.
2. Exercise two isolated browser sessions against the real server. Inspect messages for leaks on join, draw and reconnect. Reject a wrong-seat action and retry a settled claim. Confirm both views agree on the public table and ledger.
3. Use a controlled clock to test a slow reveal, a missed claim, reserve exhaustion, two missed turns, Away and return. Restart mid-hand after a payment. Compare the recovered state and final ledger with an uninterrupted run.
4. Play a complete hand on two devices. Record the viewport sizes and show a crowded late hand, a claim and settlement. Check both thumb positions and instant reveal. Ask the players to identify the latest discard and explain a payment. Record any untested device or usability assumption explicitly.

Start with the default table and the worked examples. Keep the provisional choices below visible in reviews. No further product decision blocks this first journey. Broader implementation depends on evidence that the journey works.

## House settings

| Setting | Default | Choices for this hand |
| --- | --- | --- |
| Minimum tai to win | 1 | 1, 2 or 3 |
| Maximum payable tai | 5 | 5, 6, 8 or uncapped |
| Base stake | 1 virtual point | Configurable |
| Discard payment | Shooter pays the full amount (包) | Configurable |
| Flower and animal bonuses | On | Configurable |
| Instant payments | On | Configurable |

**Provisional settings.** Offer stakes of 1, 2 or 5. The alternate discard rule splits the same total equally among the three losing seats for a single winner. For a triple win the shooter still pays all three winners. Give flowers and animals separate switches for their ordinary tai and instant bonuses. Keep replacement draws and special flower wins active. Turning off instant payments suppresses all immediate transfers, including Kong payments, without changing tai or final settlement. Multiply all listed point amounts by the stake once. Start everyone at zero and allow negative scores. Explicit full liability for 七抢一, robbing a Kong or 杠上包 overrides the alternate discard split.

## Play a hand

**Provisional ordinary play.** Use four copies of each rank 1–9 in Bamboo, Characters and Dots, four copies of each of the four winds and three dragons, eight unique flowers and four unique animals. That gives 148 tiles. Assign the four seats once for the hand. East deals. Give East 14 original tiles and the other seats 13 each. Record which tiles came from the original deal before replacing anything.

Expose flowers and animals and replace each until the hand contains only playable tiles. Resolve opening replacements in seat order starting with East. East may declare a winning opening hand or a legal Kong before the first discard. An opening win uses self-draw payments. East discards first if play continues. Play proceeds East, South, West, North, then East again. Draw from the front of the wall and replace from the back. If a required draw is impossible, end in a draw. Keep completed instant payments.

On a normal turn draw, resolve replacements, then win, declare a legal Kong or discard. Give eligible opponents a chance to claim or pass before advancing. A Pong takes a matching pair plus the discard. A Chow completes three consecutive ranks in one suit and is available only to the next seat. After a Chow or Pong, discard without drawing. A Kong requires a replacement. Wins outrank all other claims. Kong and Pong outrank Chow. Break equal priority by turn order after the discarder. Offer explicit passes and apply the [claim deadline](#timed-decisions). Skip seats with no legal response.

**Provisional hand values.** A standard win needs four sets and a pair. A set is a Chow, Pong or declared Kong. Count exposed sets toward the four. Also allow Thirteen Orphans, one of each suited terminal and honour plus a duplicate of any one of them. For this draft its base value is 5 tai. These are the initial base scores, before flowers, animals and situational bonuses.

| Pattern | Base tai |
| --- | ---: |
| Each dragon triplet or Kong | 1 |
| Seat wind triplet or Kong | 1 |
| Four triplets or Kongs and a pair | 2 |
| One suit plus honours, with both present | 2 |
| One suit without honours | 4 |
| Other standard shapes | 0 |

Add applicable rows once per qualifying pattern. Choose the highest legal interpretation. Thirteen Orphans uses its own base value. No other base patterns or prevailing wind bonus in this draft. A zero-base hand can qualify through bonuses.

## Who wins

A player can win on their own draw or on a legal claim. Count qualifying flowers, animals and situational tai toward the minimum. The triple-win bonus is the sole exception to this eligibility calculation. Cap the payable tai after bonuses. No hand exceeds the configured cap. Instant payments sit outside it.

- **One or two winning claims on a discard.** The nearest eligible claimant in turn order after the shooter wins (截胡). Response speed cannot change priority.
- **Three winning claims (一炮三响).** All three must qualify independently and claim. Add 1 tai to each, apply each cap separately, then charge the shooter each settlement. If only two qualify, resolve by proximity. Never use the extra tai to qualify the third player.
- **Passing a win (过胡).** After declining a legal win on a discard, the player cannot win from another discard until they complete their next draw. A Chow or Pong alone does not clear the restriction. Self-draw remains legal. Passing an ordinary meld is not passing a win.

**Provisional claim details.** A player who takes a lesser action while a legal win was available has passed the win. Resolve simultaneous robbery claims like discard wins. Treat robbery as a discard claim for the pass restriction. Reject late, repeated, illegal and out-of-turn actions without changing the hand or paying twice.

## Settlement

One share equals the base stake multiplied by 2 raised to the power of (payable tai − 1). Each winner receives three shares. On a discard, the shooter pays all three by default. On self-draw (自摸), each opponent pays one share. Self-draw by itself adds no tai.

| Payable tai | One share at stake 1 | Winner receives |
| ---: | ---: | ---: |
| 1 | 1 | 3 |
| 2 | 2 | 6 |
| 3 | 4 | 12 |
| 4 | 8 | 24 |
| 5 | 16 | 48 |

Continue doubling above 5 when the settings allow it. Keep each transfer balanced across the table. Count an earlier instant payment exactly once in the final net change, even if its recipient loses the hand.

## Flowers and animals

Expose each bonus tile immediately. Replace it unless the hand has ended. Each completed combination pays once, even if the same tile completes several combinations. The table below gives amounts **per opponent** at stake 1.

| Event | Tai | Instant payment | Entire combination in original deal |
| --- | ---: | ---: | ---: |
| Each animal | 1 | 0 | 0 |
| Cat + rat | 0 extra | 1 | 2 |
| Rooster + centipede | 0 extra | 1 | 2 |
| All four animals | 0 extra | 2 extra | 4 extra |
| Each flower matching the seat | 1 | 0 | 0 |
| Both flowers matching the seat | 0 extra | 1 | 2 |
| All four seasons | 1 extra | 2 | 4 |
| All four plants | 1 extra | 2 | 4 |

| Seat | Season | Plant |
| --- | --- | --- |
| East (1) | Spring 春 | Plum 梅 |
| South (2) | Summer 夏 | Orchid 兰 |
| West (3) | Autumn 秋 | Chrysanthemum 菊 |
| North (4) | Winter 冬 | Bamboo 竹 |

Check original-deal status separately for each combination. A replacement during the opening deal counts as a draw, even before East's first discard. A pair already paid at double keeps that payment if the fourth animal appears later.

### Winning with flowers

- **八仙过海.** Collecting all eight flowers ends the hand immediately at maximum tai, even without a complete hand.
- **七抢一.** If one player already holds seven flowers and another player then draws the eighth, the seven-flower holder claims it and wins immediately at maximum tai. The player who drew it pays the entire settlement. Credit the flower and all newly completed combinations to the winner. All three opponents still pay their shares of those instant bonuses.
- **Order matters.** If someone already holds one flower when another player collects their seventh, play continues. No retroactive claim.
- Settle all newly completed instant bonuses as well as the special win. Never reverse an earlier bonus.

**Provisional edge cases.** Treat all original tiles as dealt simultaneously. An opening split of seven and one does not trigger 七抢一. Later replacement draws can trigger it. All eight collected personally use self-draw payments. At an uncapped table, use 8 payable tai for these two special wins because there is no finite maximum. Special flower wins take precedence over ordinary replacement wins.

## Kongs and replacement draws

| Declaration | How it arises | Instant payment at stake 1 |
| --- | --- | --- |
| Concealed (暗杠) | Four identical tiles in hand | Each opponent pays 2 |
| Exposed (明杠) | Claim a discard with three matching tiles | The discarder pays 3 in total |
| Added (加杠) | Upgrade a declared Pong with the fourth tile | Each opponent pays 1 |

**Robbing a Kong (抢杠胡).** Before paying for an added Kong, allow opponents to claim its tile for a legal win. Only Thirteen Orphans may rob a concealed Kong. A successfully robbed Kong earns no instant payment and no replacement draw. Add 1 tai to the winner and charge the declarer the entire settlement for a single winner. A discard that could form an exposed Kong is subject to ordinary win priority.

**Winning from a replacement.** Keep a successful Kong's payment even if the replacement wins the hand. Apply these rules only to a win on the uninterrupted replacement sequence.

| Sequence ending in a win | Extra tai | Who pays |
| --- | ---: | --- |
| One or more flowers or animals without a Kong | 1 total | All opponents equally |
| Concealed or added Kong (杠上开花) | 1 | All opponents equally |
| Exposed Kong (杠上包) | 1 | The original discarder pays all |
| Consecutive successful Kongs | 1 per Kong | Keep the original exposed Kong's liability if present, otherwise split equally |

Compulsory flower or animal replacements preserve the chain. If the chain includes a Kong, **only the Kong replacement bonus applies**. Count the tiles' own tai and instant payments as usual. A discard ends the chain.

## Examples players can check

These examples describe visible outcomes. Each starts a separate hand. Amounts are changes for the specified events only.

| Situation | Expected outcome |
| --- | --- |
| A valid hand has zero base tai and one cat. | It qualifies at minimum 1 and earns 3 points. At minimum 2 it cannot win without another tai. |
| A 4-tai hand wins on a discard, then the same scenario is played as self-draw. | The winner gains 24 either way. The shooter loses 24 in the first case. Each opponent loses 8 in the second. |
| East discards. West responds before South. Both claim legal wins. | South alone wins. No response can settle the discard twice. |
| After East's discard, South, West and North claim with 2, 3 and 5 tai. | They settle at 3, 4 and 5 tai. They gain 12, 24 and 48. East loses 84. |
| The three hands instead have 2, 3 and 0 tai before the triple bonus. | North cannot qualify. South alone wins at 2 tai and East pays 6. |
| South passes a legal win, then sees another winning discard before drawing. | South cannot claim it. South may win on their next draw and may claim subsequent legal discards. |
| All four animals come in the original deal. | Each opponent pays 2 + 2 + 4. The collector gains 24 immediately and has 4 animal tai. |
| An original cat pairs with a rat drawn while replacing an opening flower. | Each opponent pays 1. The collector gains 3, even before the first discard. |
| East has seven flowers, missing Plum. South draws Plum. | East gains 48 from South and 3 from each opponent for the seat pair and plant set. Net changes are East +57, South −51, West −3, North −3. |
| An exposed Kong leads to a flower, a concealed Kong and a winning replacement. The hand has 1 tai before replacement bonuses. | Settle at 3 tai. The original shooter pays 12 for the win. The two Kong payments remain. There is no third replacement bonus. |
| A player robs an added Kong with a valid zero-base hand and no other tai. | The robbery adds 1 tai, enough to win. The declarer pays 3. Nobody pays for the attempted Kong. |

## What remains provisional

The principal open decisions are ordinary hand values and special hands beyond Thirteen Orphans, the alternate settings, and the value of a maximum-tai flower win when the cap is disabled. The provisional rules above give each a concrete outcome for this draft. If a decision changes, update the affected examples and settings together before comparing builds.
