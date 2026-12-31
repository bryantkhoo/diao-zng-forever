# Diao Zng Forever

Use Go 1.27 and Node 26. Run `go build -o /tmp/dzf . && /tmp/dzf` from the repository root. In another terminal run `node checks/lobby.mjs`. Expect two distinct seats, a shared roster and a private return, followed by the revision from `/health`. Stop the server with Ctrl+C and remove the temporary binary. This probe uses a fresh room and checks only the lobby.
