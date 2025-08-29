package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

type App struct {
	storage string
	version string
}

func main() {
	app := &App{
		version: "1.0.0",
	}

	if err := app.initStorage(); err != nil {
		log.Fatal("Failed to initialize storage:", err)
	}

	fmt.Printf("Cortex v%s started\n", app.version)
	fmt.Printf("Storage location: %s\n", app.storage)

	profile := &Profile{
		Username: "test-user",
		Settings: map[string]any{
			"version": app.version,
			"initialized": true,
		},
	}
	
	if err := app.saveProfile(profile); err != nil {
		log.Printf("Failed to save test profile: %v", err)
	} else {
		fmt.Printf("Test profile saved to: %s/profile.json\n", app.storage)
	}

	fmt.Println("Cortex tray simulation running...")
	fmt.Println("Available actions:")
	fmt.Println("  - Opening setup URL in browser")
	fmt.Println("  - Profile management active")
	fmt.Println("  - Storage system operational")
	
	app.openWebView()

	// Simulate tray behavior - run for 10 seconds
	fmt.Println("Simulating system tray behavior (Ctrl+C to exit)...")
	
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-c:
			fmt.Println("\nCortex tray application exiting...")
			return
		case <-ticker.C:
			app.showProfile()
		}
	}
}

func (a *App) openWebView() {
	url := fmt.Sprintf("https://%s.launcher.cortex.protocol7.net", a.version)
	fmt.Printf("Opening setup URL: %s\n", url)
	
	browsers := []string{"chromium-browser", "google-chrome", "firefox"}
	for _, browser := range browsers {
		cmd := exec.Command(browser, "--app="+url, "--window-size=800,600")
		if err := cmd.Start(); err == nil {
			fmt.Printf("Opened in %s\n", browser)
			return
		}
	}
	log.Printf("No browser found - would open: %s", url)
}

func (a *App) showProfile() {
	profile, err := a.loadProfile()
	if err != nil {
		log.Printf("Failed to load profile: %v", err)
		return
	}
	
	fmt.Printf("📋 Profile: %s | Storage: %s | Version: %s\n", 
		profile.Username, a.storage, a.version)
}

func (a *App) initStorage() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	a.storage = filepath.Join(homeDir, ".cortex")
	return os.MkdirAll(a.storage, 0755)
}

