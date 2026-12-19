package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

func notifyDiscord(cfg Config) {
	if cfg.WebhookURL == "" {
		log.Println("DISCORD_WEBHOOK_URL not set; skipping notification")
		return
	}
	// small delay to let server start
	time.Sleep(500 * time.Millisecond)

	host := cfg.PortalHost
	if host == "" {
		ip, err := lanIPv4()
		if err != nil {
			log.Printf("lan ip detection failed: %v", err)
			return
		}
		host = ip
	}
	url := fmt.Sprintf("http://%s:%s", host, cfg.Port)

	payload := map[string]any{
		"embeds": []map[string]any{
			{
				"title":       "Chromebook LAN Web Terminal Portal",
				"description": fmt.Sprintf("Server aktif. Buka: %s", url),
				"color":       3066993,
				"fields": []map[string]string{
					{"name": "Hostname", "value": hostname(), "inline": "true"},
					{"name": "URL", "value": url, "inline": "true"},
				},
			},
		},
	}
	b, _ := json.Marshal(payload)
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(cfg.WebhookURL, "application/json", bytes.NewReader(b))
	if err != nil {
		log.Printf("discord webhook failed: %v", err)
		return
	}
	defer resp.Body.Close()
	log.Printf("discord notification sent: %s (status %d)", url, resp.StatusCode)
}

func lanIPv4() (string, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			if ip.To4() != nil {
				return ip.String(), nil
			}
		}
	}
	return "", fmt.Errorf("no LAN IPv4 found")
}

func hostname() string {
	h, _ := os.Hostname()
	if h == "" {
		return "chromebook"
	}
	return h
}
