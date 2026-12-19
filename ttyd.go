package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

var ttydCmd *exec.Cmd

func startTTYD(cfg Config) error {
	bin := cfg.TTYDBin
	if _, err := exec.LookPath(bin); err != nil {
		return fmt.Errorf("ttyd not found: %w", err)
	}
	args := []string{
		"-i", "127.0.0.1",
		"-p", cfg.TTYDPort,
		"-W",
		"-a",
		"-b", "/terminal",
		"-t", "fontSize=18",
		"-t", "lineHeight=1.3",
		"-t", "cursorBlink=true",
		"-t", "scrollback=10000",
		"tmux", "new-session", "-A", "-s", "main",
	}
	cmd := exec.Command(bin, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	// Ensure common tool dirs are on PATH (important under systemd).
	env := os.Environ()
	extra := []string{
		"/home/" + os.Getenv("USER") + "/.npm-global/bin",
		"/home/" + os.Getenv("USER") + "/.local/bin",
		"/home/" + os.Getenv("USER") + "/go/go/bin",
		"/home/" + os.Getenv("USER") + "/go1.23/bin",
		"/usr/local/bin",
	}
	// build augmented PATH
	pathVal := os.Getenv("PATH")
	for _, d := range extra {
		if _, err := os.Stat(d); err == nil {
			pathVal = d + ":" + pathVal
		}
	}
	env = append(env, "PATH="+pathVal)
	cmd.Env = env
	if err := cmd.Start(); err != nil {
		return err
	}
	ttydCmd = cmd
	log.Printf("started ttyd pid=%d on 127.0.0.1:%s", cmd.Process.Pid, cfg.TTYDPort)
	// Wait in goroutine to avoid zombie; log exit.
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("ttyd exited: %v", err)
		}
	}()
	return nil
}

func stopTTYD() {
	if ttydCmd != nil && ttydCmd.Process != nil {
		_ = ttydCmd.Process.Kill()
	}
}

func isTTYDRunning(cfg Config) bool {
	out, err := exec.Command("pgrep", "-f", "ttyd.*"+cfg.TTYDPort).Output()
	return err == nil && strings.TrimSpace(string(out)) != ""
}
