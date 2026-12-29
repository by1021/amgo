// Local Android smoke fixture. Use the normal Host routes, pairing and WebSocket.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"

	"amgo/server/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	node, code := os.Getenv("FIXTURE_NODE"), os.Getenv("FIXTURE_CODE")
	if node == "" || code == "" {
		log.Fatal("run from android-host.smoke.test.mjs")
	}
	err := app.Start(ctx, "127.0.0.1:19885", app.StartOptions{
		NoRelayer:  true,
		E2EEConfig: app.E2EEConfig{Enabled: true, NodeID: node, PairingSecret: code},
	})
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
