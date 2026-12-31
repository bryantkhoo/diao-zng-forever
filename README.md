# Diao Zng Forever

Play a private hand of [Singapore Mahjong](SPEC.md) in two browsers with two regulars. The server keeps the wall, concealed hands and room history in a local PostgreSQL database. Use virtual points only.

## Play locally

Use Go 1.27, Node 26 with npm, Docker, OpenSSL and a landscape browser. From the repository root, run `./local.sh`. This builds the web client, starts PostgreSQL 17 on loopback port 55497 and starts the game at [127.0.0.1:8097](http://127.0.0.1:8097). Check `curl -fsS http://127.0.0.1:8097/health` against `git rev-parse HEAD` on a clean build.

1. Open the game, choose a name and create a room. Copy the link into a separate browser or private window. Join with another name and check both players see the same seats and house rules.
2. The host deals. Tap a tile and confirm, or drag it to the table. Tap a new draw to reveal it or slide up slowly. Switch sides with the arrows beside the rack. A claim lasts five seconds. A turn lasts fifteen seconds before it starts spending the sixty-second reserve.
3. Refresh in the same tab to reclaim your seat. The tab stores a private return token. Closing it can lose access. Anyone with the invite can take a vacant seat between hands.
4. At settlement, scroll the results panel to the ledger. Compare the reason and amount with the other browser. Deal again to reset hand points and keep session totals.

For a phone on the same trusted private Wi-Fi, start with `ADDR=0.0.0.0:8097 ./local.sh`. Open the computer's LAN address on **both** devices before creating the room so the invite uses that address. This exposes unencrypted HTTP and WebSocket traffic on local interfaces. Keep it off public networks. Record both viewport sizes, a crowded table, a claim and settlement. Ask each player which tile was just discarded and why a transfer occurred. Check both thumbs and instant reveal on the phone.

Stop the game with Ctrl+C and PostgreSQL with `./local.sh stop`. The Docker volume and ignored `.local/password` persist between runs. To use an existing dedicated local database instead, set `DATABASE_URL`. Run one server per database. Rebuild with the same rules version when resuming rooms.

## Verify

Run `./local.sh test` for race-enabled Go tests and vet. The tests include the worked examples, 128 seeded hands, timeout and control changes, and a comparison of replay after payment with uninterrupted play. Plain `go test ./...` skips PostgreSQL coverage unless `TEST_DATABASE_URL` is set.

With the server running, use a second terminal from the repository root.

```sh
node checks/lobby.mjs
node checks/wire.mjs
npm ci --prefix checks
node checks/browser.mjs
```

The first two probes check seat recovery and replacement, four distinct connections, rejected actions, public state, settlement and rematch. The last probe requires installed Google Chrome. It drives two isolated contexts at 1366×768 and 844×390, inspects socket frames and saves previews to `.local/preview/`. Phone input is emulated. Hands are shuffled. Repeat if a hand finishes before the needed draw, claim or late table. Each probe creates a new local room.

For a real process restart, build `go build -o .local/dzf .` after running the local setup. Point `TEST_DATABASE_URL` at an **isolated disposable PostgreSQL database** with no server using it. Run `node checks/restart.mjs`. The probe starts its own game on port 18097, kills it after an instant payment, restarts it and compares each returning seat's view and deadline. The disposable database retains its test rooms.
