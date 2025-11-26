# tunnelkit

A small reverse TCP tunnel and port forwarder written in Go.

`tunnelkit` lets a client behind NAT or a firewall keep a control connection to a public server. When traffic reaches the server's public listener, the server asks the client to open a matching data stream and forwards bytes to the client's local service.

## Features

- Reverse TCP tunnel with separate control and data channels
- Single exposed backend per server instance
- Token check for client registration and data attachment
- Control-channel heartbeat to keep long-lived agent sessions active
- Minimal YAML config parser with sample configs
- Clean line-based control protocol
- Pure Go, stdlib-first implementation

## Build

```bash
go build -o tunnelkit .
```

## Usage

Start the server:

```bash
tunnelkit server --config examples/server.yml
```

Start the client:

```bash
tunnelkit client --config examples/client.yml
```

Then connect to the server's `public_addr` and the traffic will be forwarded to the client's `target_addr`.

## Config format

Server:

```yaml
control_addr: 0.0.0.0:7000
public_addr: 0.0.0.0:8000
data_addr: 0.0.0.0:9000
token: demo-token
```

Client:

```yaml
name: app-1
control_addr: 127.0.0.1:7000
data_addr: 127.0.0.1:9000
target_addr: 127.0.0.1:8080
token: demo-token
```

## Protocol

Control channel:

- `REGISTER <name> <token>`
- `OPEN <session-id>`
- `PING`
- `PONG`

Data channel:

- `CONNECT <session-id> <token>`
- `OK connected`

## Tests

```bash
GOCACHE=/tmp/gocache-tunnelkit go test ./...
```

## Notes

This version is intentionally scoped for one active backend client per server process. That keeps the core lifecycle, stream bridging, and session handoff logic easy to inspect and extend.
