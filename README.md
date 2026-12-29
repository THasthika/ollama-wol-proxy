# ollama-wol-proxy

A lightweight, zero-dependency Go reverse proxy for [Ollama](https://ollama.com/) that automatically sends Wake-on-LAN (WoL) magic packets with retries when the GPU host is asleep or powered off, waits until Ollama responds, and transparently proxies the request (including streaming responses).

## Features

- **Zero external dependencies** — built entirely with the Go standard library.
- **Automatic Wake-on-LAN + retries** — checks backend health before waking and periodically re-sends magic packets in case a UDP packet is dropped.
- **Concurrent-safe** — serializes wake attempts with a mutex so burst requests don't spam WoL packets.
- **Streaming ready** — flushes immediately (`FlushInterval = -1`) for token-by-token responses.
- **Graceful shutdown** — handles `SIGINT`/`SIGTERM` cleanly.

## Configuration

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `OLLAMA_MAC` | Yes | — | Target NIC MAC address (e.g., `fe:86:7e:61:82:f0`). |
| `OLLAMA_TARGET` | No | `http://192.168.1.50:11434` | Upstream Ollama base URL. |
| `LISTEN_ADDR` | No | `:11434` | Address and port the proxy listens on. |
| `WOL_BROADCAST` | No | `255.255.255.255:9` | UDP broadcast address (prefer subnet broadcast like `192.168.1.255:9`). |
| `WAKE_TIMEOUT` | No | `2m` | Max duration to wait for Ollama to come online. |
| `POLL_INTERVAL` | No | `2s` | How often to poll Ollama's `/` health endpoint while waking. |
| `WOL_INTERVAL` | No | `10s` | How often to re-send the WoL packet while still offline. |
| `HEALTH_TIMEOUT` | No | `2s` | Timeout for each individual health check request. |

## Running Locally

```bash
cp .env.example .env
# Edit .env with your target host's IP and MAC address
export $(grep -v '^#' .env | xargs)
go run ./cmd/proxy