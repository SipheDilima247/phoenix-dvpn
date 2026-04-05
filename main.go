// main.go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/libp2p/go-libp2p"
    "github.com/libp2p/go-libp2p/core/host"
    "github.com/libp2p/go-libp2p/core/network"
    "github.com/libp2p/go-libp2p/core/peer"
    "github.com/multiformats/go-multiaddr"
    "github.com/wailsapp/wails/v2/pkg/runtime"
)

var (
    h         host.Host
    totalMB   float64
    clients   int
)

type App struct {
    ctx context.Context
}

func NewApp() *App {
    return &App{}
}

func (a *App) startup(ctx context.Context) {
    a.ctx = ctx
    go startNode(a.ctx)
}

func startNode(ctx context.Context) {
    var err error
    h, err = libp2p.New()
    if err != nil {
        runtime.LogError(ctx, "Failed to start node: "+err.Error())
        return
    }

    runtime.EventsEmit(ctx, "status", "ONLINE")
    runtime.EventsEmit(ctx, "peerid", h.ID().String())

    addr := fmt.Sprintf("/ip4/0.0.0.0/tcp/%d", 4001)
    for _, a := range h.Addrs() {
        full := a.Encapsulate(multiaddr.StringCast("/p2p/"+h.ID().String()))
        runtime.EventsEmit(ctx, "connectaddr", full.String())
        break
    }

    runtime.LogInfo(ctx, "Node running on "+addr)

    h.SetStreamHandler("/phoenix/1.0", func(s network.Stream) {
        clients++
        runtime.EventsEmit(ctx, "clients", clients)
        runtime.LogInfo(ctx, "Client connected: "+s.Conn().RemotePeer().String())

        buf := make([]byte, 1024*64)
        for {
            n, err := s.Read(buf)
            if n > 0 {
                totalMB += float64(n) / (1024 * 1024)
                runtime.EventsEmit(ctx, "bytes", totalMB)
            }
            if err != nil {
                clients--
                runtime.EventsEmit(ctx, "clients", clients)
                break
            }
        }
        s.Close()
    })

    select {}
}

func (a *App) GetStatus() string {
    if h != nil {
        return "ONLINE — EARNING"
    }
    return "OFFLINE"
}

func (a *App) GetBytes() float64 {
    return totalMB
}

func (a *App) GetClients() int {
    return clients
}