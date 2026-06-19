package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/ReidMason/game-host/server/cmd"
)

func main() {
	hosts := refreshHosts([]cmd.Host{})

	go func() {
		for {
			hosts = refreshHosts(hosts)
			time.Sleep(1 * time.Second)

			for _, host := range hosts {
				if host.Healthy {
					log.Printf("host %d is healthy", host.Id)
				} else {
					log.Printf("host %d is not healthy", host.Id)
				}
			}
		}
	}()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, "ok")
	})

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, "game-host")
	})

	mux.HandleFunc("POST /hosts", func(w http.ResponseWriter, r *http.Request) {
		var host cmd.Host
		if err := json.NewDecoder(r.Body).Decode(&host); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		hosts = append(hosts, host)
	})

	addr := ":8080"
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func refreshHosts(hosts []cmd.Host) []cmd.Host {
	client := &http.Client{Timeout: 5 * time.Second}
	refreshed := make([]cmd.Host, len(hosts))
	copy(refreshed, hosts)

	for i := range refreshed {
		refreshed[i].Healthy = checkHealth(client, refreshed[i].Address)
	}

	return refreshed
}

func checkHealth(client *http.Client, address string) bool {
	resp, err := client.Get(strings.TrimRight(address, "/") + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false
	}

	return strings.TrimSpace(string(body)) == "ok"
}
