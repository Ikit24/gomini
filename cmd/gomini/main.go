package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Ikit24/gomini/internal/database"
	"github.com/Ikit24/gomini/internal/gemini"
	"github.com/Ikit24/gomini/internal/handlers"
	"github.com/Ikit24/gomini/internal/llm"
	"github.com/Ikit24/gomini/internal/openai"
	"github.com/Ikit24/gomini/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/joho/godotenv"
)

func main() {
	//Try to find the OS-specific config folder
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("Could not find user config directory: %v", err)
	}

	//Define app config directory and ensure it exists
	appConfigDir := filepath.Join(configDir, "gomini")
	if err := os.MkdirAll(appConfigDir, 0755); err != nil {
		log.Fatalf("Failed to create config directory: %v", err)
	}

	//Construct path for the .env file and attempt to load it
	envPath := filepath.Join(appConfigDir, ".env")
	_ = godotenv.Load(envPath)

	ctx := context.Background()

	var fileFlag = flag.String("file", "", "path to a file to attach as a context")

	flag.Parse()

	var fileContent string
	if *fileFlag != "" {
		data, err := os.ReadFile(*fileFlag)
		if err != nil {
			log.Fatal("couldn't open file", err)
		}
		fileContent = string(data)
	}

	//Grab apikey, whether it came from the .env file or the system environment
	var providers []llm.ChatProvider
	
	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		client := openai.NewClient(apiKey)
		providers = append(providers, client)
	}

	if apiKey := os.Getenv("GEMINI_API_KEY"); apiKey != "" {
		client, err := gemini.NewClient(ctx, apiKey, fileContent)
		if err != nil {
			log.Fatal("couldn't initialize gemini client", err)
		}
		providers = append(providers, client)
	}
	
	if len(providers) == 0 {
		log.Fatal("couldn't initialize app")
	}

	dbPath := filepath.Join(appConfigDir, "gomini.db")
	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatal("couldn't open database", err)
	}
	defer db.Close()

	if err := db.PurgeEmptyMessages(); err != nil {
		log.Printf("warning: Failed to auto-purge empty messages from the database: %v", err)
	}

	servr := handlers.NewServer(db, providers)

	user, err := db.GetUserByName("ati")
	if err != nil {
		log.Fatalf("failed to query database for user: %v", err)
	}

	if user == nil {
		user = &database.User{
			Name:  "ati",
			Email: "ati@local.dev",
		}
		err = db.CreateUser(user)
		if err != nil {
			log.Fatalf("failed to bootstrap local user: %v", err)
		}
	}

	sessions, err := db.GetSessionsByUserID(user.ID)
	if err != nil {
		log.Fatalf("failed to fetch past sessions: %v", err)
	}

	go func() {
		log.Println("🚀 Server running on http://localhost:8080")
		if err := servr.ListenAndServe(":8080"); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	p := tea.NewProgram(
		tui.InitialModel(db, providers, user.ID, sessions),
		tea.WithAltScreen(),
	)
	if _, err := p.Run(); err != nil {
		fmt.Printf("TUI error: %v\n", err)
		os.Exit(1)
	}
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	err = servr.Shutdown(shutdownCtx)
	if err != nil {
		log.Printf("HTTP server Shutdown: %v", err)
	}
}
