# phoenix-dvpn

A Wails desktop application combining a Go backend with a Vite frontend.

The app is named `phoenix-dvpn` and is built using:
- Go backend with `github.com/wailsapp/wails/v2`
- libp2p networking via `github.com/libp2p/go-libp2p`
- Vite frontend served from `frontend/`

## What this project does

The Go backend starts a libp2p node on application startup and exposes status information to the frontend.
It emits runtime events for:
- node status
- peer ID
- connect address
- number of connected clients
- total bytes received

The frontend is a Vite app that currently includes a greeting UI and is wired to call Wails backend methods.

## Requirements

- Go 1.24+
- Node.js (recommended 18+)
- npm
- Wails v2 CLI installed (`wails`)

## Setup

From the project root:

```bash
npm install
```

This installs frontend dependencies in `frontend/`.

## Development

Run the app with hot reload using Wails:

```bash
wails dev
```

This starts the Vite development server and launches the desktop application.

## Build

To create a production build of the desktop application:

```bash
wails build
```

The output binary is configured by `wails.json` and will be generated in the Wails output folder.

## Project structure

- `main.go` - Go application entry point, starts the libp2p host and manages runtime events.
- `app.go` - Wails application struct and example greeting method.
- `frontend/` - Vite frontend application.
  - `src/main.js` - Frontend entrypoint.
  - `src/app.js` - Example frontend logic for greeting.
- `wails.json` - Wails configuration.
- `go.mod` / `go.sum` - Go module dependencies.

## Notes

This repository is a Wails-based desktop app scaffold with an in-progress libp2p node integration. The frontend and backend are currently set up to demonstrate both a greeting interaction and live node status events.
