# First playable hand
Integration bee/playable from 734fcc6 to main. Bee owns integration. Stop for human review, no merging, deployment or paid services. Follow [SPEC.md](SPEC.md#bootstrap-handoff), including provisional defaults. One integrated PR. Verify each increment locally.

1. Verified e9928c4, Bee. Two sockets see both seats. Reconnect restores the right seat.
2. Verified 4280ff1 from bee/rules 4b8cc5d. Writes paused. Singapore hand, fair bots, eleven examples, seeded conservation and replay.
3. Client 8aa4e6c on bee/web integrated as 2b22d5a. Writes paused. HDB room and landscape table. Check both reveal gestures, claim, payments and rematch.
4. Bee, integrated with rules, local race and recovery tests passed. Room timing, private choices, PostgreSQL durability and recovery. Simulate deadlines and retry after payment.
5. In progress Bee. Two browser contexts, leak checks, real device play and human payment comprehension. Record gaps, preview and review.

Bootstrap e9928c4 passed checks/lobby.mjs three times. One parallel round for this PR, Bee implements server and integrates. No worker publication. Verify via go test, local Chrome and disposable postgres:17-alpine.
