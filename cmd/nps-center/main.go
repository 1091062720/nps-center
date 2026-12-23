package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"nps-center/internal/api"
	"nps-center/internal/auth"
	"nps-center/internal/crypto"
	"nps-center/internal/deployer"
	"nps-center/internal/monitor"
	"nps-center/internal/npsclient"
	"nps-center/internal/store"
	"nps-center/web"
)

var Version = "1.0.0"

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	addr := flag.String("addr", envOr("NPS_CENTER_ADDR", ":9080"), "HTTP listen address")
	dataDir := flag.String("data", envOr("NPS_CENTER_DATA", "./data"), "Persistent data directory")
	initUser := flag.String("admin-user", envOr("NPS_CENTER_ADMIN_USER", "admin"), "Initial admin username")
	initPass := flag.String("admin-pass", envOr("NPS_CENTER_ADMIN_PASS", ""), "Initial admin password (auto-generated if empty)")
	flag.Parse()

	box, err := crypto.LoadOrCreate(*dataDir)
	if err != nil {
		log.Fatalf("init crypto box: %v", err)
	}
	authMgr, err := auth.LoadOrCreate(*dataDir)
	if err != nil {
		log.Fatalf("init auth manager: %v", err)
	}
	st, err := store.Open(*dataDir, box)
	if err != nil {
		log.Fatalf("open sqlite store: %v", err)
	}
	defer st.Close()

	pass := *initPass
	if pass == "" {
		pass = crypto.RandomString(12)
	}
	created, err := st.EnsureAdmin(*initUser, pass)
	if err != nil {
		log.Fatalf("ensure admin: %v", err)
	}
	if created {
		log.Printf("=================================================")
		log.Printf("NPS Center initialized!")
		log.Printf("Admin Username: %s", *initUser)
		log.Printf("Admin Password: %s", pass)
		log.Printf("=================================================")
	}

	client := npsclient.New()
	collector := monitor.New(st, client)
	dep := deployer.New(st, client, collector)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	collector.Start(ctx)

	srv := api.NewServer(Version, st, authMgr, client, collector, dep, web.DistFS)
	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           srv.Router(),
		ReadHeaderTimeout: 15 * time.Second,
	}

	go func() {
		log.Printf("NPS Center v%s listening on %s (data=%s)", Version, *addr, *dataDir)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Printf("shutting down...")
	cancel()
	sdCtx, sdCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer sdCancel()
	_ = httpServer.Shutdown(sdCtx)
}
