package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"gopkg.in/yaml.v3"

	"github.com/drummonds/goNote/internal/client"
	"github.com/drummonds/goNote/internal/downloader"
	"github.com/drummonds/goNote/internal/ratelimit"
	"github.com/drummonds/goNote/internal/state"
	"github.com/drummonds/goNote/pkg/models"
)

const (
	version = "1.0.0"
)

var (
	configFile = flag.String("config", "config.yaml", "Path to configuration file")
	showVersion = flag.Bool("version", false, "Show version information")
	useMock = flag.Bool("mock", false, "Use mock client for testing (does not connect to Evernote)")
)

func main() {
	flag.Parse()

	if *showVersion {
		fmt.Printf("Evernote Downloader v%s\n", version)
		os.Exit(0)
	}

	// Load configuration
	config, err := loadConfig(*configFile)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Validate configuration
	if err := validateConfig(config); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// Create rate limiter
	rateLimiter := ratelimit.NewTokenBucketLimiter(
		config.MaxRequestsPerSecond,
		config.BurstSize,
	)

	// Create state manager
	var stateMgr state.Manager
	if config.EnableResume {
		stateMgr = state.NewFileStateManager(config.StateFile)
	} else {
		stateMgr = state.NewMemoryStateManager()
	}

	// Create Evernote client
	var evernoteClient client.EvernoteClient
	if *useMock {
		log.Println("WARNING: Using mock client for testing")
		// In test mode, you could initialize a mock client here
		log.Fatal("Mock mode is not yet implemented. Remove --mock flag to use real Evernote API.")
	} else {
		clientConfig := &client.Config{
			DeveloperToken: config.DeveloperToken,
			SandboxMode:    config.SandboxMode,
		}

		evernoteClient, err = client.NewEvernoteClient(clientConfig)
		if err != nil {
			log.Fatalf("Failed to create Evernote client: %v", err)
		}
	}

	// Create downloader
	dl := downloader.New(
		evernoteClient,
		stateMgr,
		rateLimiter,
		config,
		nil, // Use default logger
	)

	// Set up context with cancellation for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("\nReceived interrupt signal. Shutting down gracefully...")
		log.Println("State will be saved. You can resume by running the command again.")
		cancel()
	}()

	// Run the downloader
	log.Println("Starting Evernote download...")
	log.Printf("Output directory: %s", config.OutputDirectory)
	log.Printf("Export formats: %v", config.ExportFormats)
	log.Printf("Rate limit: %.2f requests/second (burst: %d)", config.MaxRequestsPerSecond, config.BurstSize)

	if err := dl.Run(ctx); err != nil {
		if err == context.Canceled {
			log.Println("Download cancelled by user.")
			os.Exit(130) // Standard exit code for SIGINT
		}
		log.Fatalf("Download failed: %v", err)
	}

	log.Println("Download completed successfully!")
}

// loadConfig loads configuration from a YAML file
func loadConfig(filename string) (*models.Config, error) {
	// If config file doesn't exist, use defaults
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		log.Printf("Config file %s not found, using defaults", filename)
		config := models.DefaultConfig()

		// Try to get developer token from environment variable
		if token := os.Getenv("EVERNOTE_DEVELOPER_TOKEN"); token != "" {
			config.DeveloperToken = token
		}

		return config, nil
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	config := models.DefaultConfig()
	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Override with environment variable if set
	if token := os.Getenv("EVERNOTE_DEVELOPER_TOKEN"); token != "" {
		config.DeveloperToken = token
	}

	return config, nil
}

// validateConfig validates the configuration
func validateConfig(config *models.Config) error {
	if config.DeveloperToken == "" {
		return fmt.Errorf("developer_token is required (set in config file or EVERNOTE_DEVELOPER_TOKEN environment variable)")
	}

	if config.OutputDirectory == "" {
		return fmt.Errorf("output_directory is required")
	}

	if config.MaxRequestsPerSecond <= 0 {
		return fmt.Errorf("max_requests_per_second must be greater than 0")
	}

	if config.BurstSize <= 0 {
		return fmt.Errorf("burst_size must be greater than 0")
	}

	if len(config.ExportFormats) == 0 {
		return fmt.Errorf("at least one export format must be specified")
	}

	// Validate export formats
	validFormats := map[string]bool{
		"enex": true,
		"txt":  true,
		"yaml": true,
	}

	for _, format := range config.ExportFormats {
		if !validFormats[format] {
			return fmt.Errorf("invalid export format: %s (valid: enex, txt, yaml)", format)
		}
	}

	return nil
}
