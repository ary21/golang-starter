package main

import (
    "log"

    "github.com/ekonurarifin/myapp/internal/config"
    "github.com/ekonurarifin/myapp/internal/server"
)

func main() {
    // 1. Load Configuration
    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("Failed to load configuration: %v", err)
    }

    // 2. Initialize and Start Server
    srv := server.New(cfg)
    
    if err := srv.Start(); err != nil {
        log.Fatalf("Server failed: %v", err)
    }
}
