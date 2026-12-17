# Poros

Poros is a Go prototype for creating rooms, discovering peers, and relaying messages over UDP. Today a single server process lets clients create a room, join it by a 6-character code, and broadcast messages that the server relays to everyone else in the room. It also echoes a client's address back to it and lists the other peers in its room. Direct peer-to-peer connectivity (UDP hole punching) and automatic fallback to the relay are roadmap items, not implemented yet.

*Poros* (Greek, πόρος) means "passage" or "way through".

Requires Go 1.26.3 or newer (from `go.mod`). The Python test client needs Python 3 and has no dependencies.

## Local demo (three terminals)

**Terminal 1: server**

```bash
go run .
```

```text
[SERVER]: ... UDP Server started on [::]:8080
... [HTTP DASHBOARD]: Listening on http://localhost:8081
```

The server listens on UDP port 8080 and serves the dashboard on HTTP port 8081, both on all network interfaces. Use `-udp` and `-http` to change them (for example `go run . -udp 127.0.0.1:9000 -http 127.0.0.1:9001`). There is no authentication, so run it on a trusted network.

**Terminal 2: client A creates a room**

```bash
python3 client.py
```

```text
Message to send: 0
[CLIENT]: ... Server response: room created 8LjarQ
```

**Terminal 3: client B joins it**

```bash
python3 client.py
```

```text
Message to send: 18LjarQ
[CLIENT]: ... Server response: client 127.0.0.1:61463 joined room 8LjarQ, room cap 2/4
```

The command is `1` followed by the room code that client A received (`8LjarQ` here; yours will differ).

**Client A broadcasts**

```text
Message to send: 3hello from A
[CLIENT]: ... Server response: ok
```

Client B prints the relayed message:

```text
[CLIENT]: ... Server response: hello from A
```

**Dashboard**: open <http://localhost:8081>. It shows the room, its occupancy (`2 / 4`), and both client addresses. The same data is available as JSON:

```bash
curl -s localhost:8081/api/state
```

```json
{"totalRooms":1,"totalClients":2,"rooms":[{"roomKey":"8LjarQ","maxClient":4,"clients":["127.0.0.1:55785","127.0.0.1:61463"]}]}
```

**Leaving**: when client B sends `2`, it receives `client 127.0.0.1:61463 left room 8LjarQ` and stops receiving broadcasts. Client A is not notified. When the last client leaves, the room is deleted. A client that exits without sending `2` stays listed in its room until the server restarts.

A Go version of the test client is also available: `go run . -client` (add `-udp host:port` to point it at another server). It accepts the same commands.

## Wire protocol

Every datagram starts with a one-byte opcode. The test clients turn a typed digit into that byte, so typing `3hi` sends the bytes `0x03 'h' 'i'`. The server replies with plain text.

| Opcode | Name | Payload | Server reply |
| :--- | :--- | :--- | :--- |
| `0x00` | Create | none | `room created <code>` and the sender joins the new room |
| `0x01` | Join | room code | `client <addr> joined room <code>, room cap n/4`, or `room not exist: <code>`, `room already full: <code>`, `client <addr> already in room: <code>` |
| `0x02` | Leave | none | `client <addr> left room <code>`, plus `room <code> close with no more client` if it was the last member |
| `0x03` | Broad | message bytes | `ok` to the sender; the message bytes, unchanged, to every other member |
| `0x04` | Stun | none | the sender's address as the server sees it (`ip:port`) |
| `0x05` | Discover | none | comma-separated addresses of the other members, or `no other peers in room` |
| other | | | `Unknown` |

`Stun` is a custom address-echo message, not RFC 5389/8489 STUN; standard STUN clients will not understand it. `Discover` returns peer addresses for future hole punching; nothing uses them yet.

## Current limits

- Rooms hold at most 4 clients. Room codes are random; a code collision is reported to the client instead of retried.
- A client is identified only by its source `ip:port`. There is no authentication, encryption, rate limiting, keepalive or dead-client cleanup.
- Datagrams over 1024 bytes are truncated.
- Sending Create while already in a room moves the client to the new room but leaves a stale entry in the old one.
- Only tested on localhost. Running across real networks (behind NAT) is milestone M3 in the roadmap and has not been verified.

## How it works

```text
UDP clients ──datagrams──▶ serveUDP (server.go) ──commands over channels──▶ room worker goroutine (map.go)
     ▲                                                                            │ owns RoomMap / ClientMap
     └──────────────────────────── replies and relayed messages ◀─────────────────┘
HTTP dashboard (web.go) ──GetState request over a channel──▶ room worker
```

One goroutine reads datagrams and dispatches them by opcode. All room state lives in a single worker goroutine that receives commands over buffered channels, so the maps need no mutex. If a queue is full, the client gets `server is busy try again later`. The dashboard asks the same worker for a snapshot of the state.

| File | Contents |
| :--- | :--- |
| `main.go` | Flags; starts the server or the Go test client |
| `server.go` | UDP listener and opcode dispatch |
| `map.go` | Room worker goroutine: create, join, leave, broadcast, discover |
| `service.go` | Opcode definitions |
| `util.go` | Room code generator |
| `web.go` | HTTP dashboard and `/api/state` |
| `client.go`, `client.py` | Interactive test clients |
| `server_test.go` | Loopback tests |
| `server-roadmap.md` | Milestones toward hole punching and relay fallback |

## Tests

```bash
go vet ./...
go test -race ./...
```

The tests start the server on a random loopback port and cover create/join/broadcast, isolation between rooms, leaving, room capacity, address echo, discover, and invalid input (unknown opcode, unknown room, commands sent before joining, empty datagrams). CI runs the same two commands on every push and pull request.

## Roadmap

See [`server-roadmap.md`](./server-roadmap.md): deployment across real networks, UDP hole punching, direct connection with relay fallback, and hardening (keepalives, disconnect notification, rate limits).
