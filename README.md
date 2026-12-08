# Discord Go Local Test Simulator

This repository contains a local Go simulation of an invite/join workflow and a boost workflow.

**No Discord API requests are made.** The values in `tokens.txt` are test labels, not Discord credentials. The program does not join a server or apply boosts.

## Files

- `main.go` — local workflow simulator
- `tokens.txt` — three dummy test labels
- `go.mod` — Go module definition

## Test configuration

- Guild ID: `1521135041109950574`
- Invite URL: `https://discord.gg/z3y8uBxMS`

## Run

Install Go, open a terminal in this folder, then run:

```sh
go run .
```

Choose `1` to simulate the invite workflow or `2` to simulate the boost workflow.

The program only prints local simulation messages. It does not contact Discord.
