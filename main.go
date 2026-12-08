// status-pinger: a tiny HTTP service written in Go. Listens on :8081.
// Run "pinger -healthcheck" to check a running instance (exit 0 = healthy).
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"os/user"
	"time"
)

var version = "dev" // set at build time: -ldflags "-X main.version=1.2"

func main() {
	health := flag.Bool("healthcheck", false, "check http://127.0.0.1:8081/health and exit")
	flag.Parse()
	if *health {
		c := http.Client{Timeout: 2 * time.Second}
		r, err := c.Get("http://127.0.0.1:8081/health")
		if err != nil || r.StatusCode != 200 {
			os.Exit(1)
		}
		os.Exit(0)
	}

	start := time.Now()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		name := "unknown"
		if u, err := user.Current(); err == nil {
			name = u.Username + " (uid " + u.Uid + ")"
		}
		host, _ := os.Hostname()
		json.NewEncoder(w).Encode(map[string]any{
			"service":  "status-pinger",
			"message":  os.Getenv("APP_MESSAGE"),
			"version":  version,
			"user":     name,
			"hostname": host,
			"uptime_s": int(time.Since(start).Seconds()),
		})
	})
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})
	log.Println("status-pinger", version, "listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
