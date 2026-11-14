package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"new-api-pricemap/internal/app"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"time"
)

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func main() {
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(256 << 20)
	}
	addr := flag.String("listen", envOr("PRICEMAP_LISTEN", "127.0.0.1:8787"), "HTTP listen address")
	dir := flag.String("data", envOr("PRICEMAP_DATA_DIR", "var"), "local data directory")
	recipes := flag.String("sources", envOr("PRICEMAP_SOURCES", "data/source-recipes.json"), "source recipe seed")
	pi := flag.String("pi", envOr("PRICEMAP_PI_COMMAND", ""), "Pi CLI executable or CLI JavaScript path")
	node := flag.String("node", envOr("PRICEMAP_NODE_COMMAND", "node"), "Node executable used for Pi JavaScript entry")
	extension := flag.String("extension", envOr("PRICEMAP_EXTENSION", "agent/manager-tools.ts"), "Pi business tools extension")
	origins := flag.String("origins", envOr("PRICEMAP_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173"), "allowed frontend development origins, comma separated")
	webDir := flag.String("web", envOr("PRICEMAP_WEB_DIR", "web/dist"), "built static frontend directory (SPA)")
	requireAuth := flag.Bool("auth", envBool("PRICEMAP_WEB_AUTH", true), "require web admin login")
	allowWebSetup := flag.String("allow-web-setup", envOr("PRICEMAP_ALLOW_WEB_SETUP", "auto"), "allow browser admin initialization: auto (loopback only), true, or false")
	adminUser := flag.String("admin-user", envOr("PRICEMAP_ADMIN_USER", ""), "web admin username (used with -admin-pass or initial server bootstrap)")
	adminPass := flag.String("admin-pass", os.Getenv("PRICEMAP_ADMIN_PASS"), "web admin password (recommended for server/container deployments)")
	flag.Parse()

	a, err := app.New(app.Config{
		ListenAddr:     *addr,
		DataDir:        *dir,
		Sources:        *recipes,
		PiCommand:      *pi,
		NodeCommand:    *node,
		Extension:      *extension,
		Origins:        *origins,
		Token:          os.Getenv("MANAGER_API_TOKEN"),
		WebDir:         *webDir,
		RequireWebAuth: *requireAuth,
		AllowWebSetup:  *allowWebSetup,
		AdminUser:      *adminUser,
		AdminPass:      *adminPass,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer a.Close()

	// Return startup seed allocations promptly to OS RSS.
	runtime.GC()
	debug.FreeOSMemory()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a.Start(ctx)
	srv := &http.Server{
		Addr:              *addr,
		Handler:           a.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       90 * time.Second,
	}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(c)
	}()
	log.Printf("PriceMap listening on http://%s (web=%q, auth=%v)", *addr, *webDir, *requireAuth)
	if err = srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
