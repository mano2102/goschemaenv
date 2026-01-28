package main

import (
	"fmt"
	"time"

	"github.com/mano2102/goschemaenv/config"
)

// Config struct matches your .env
type Config struct {
	Port       int               `env:"PORT" default:"8080" min:"1024" max:"65535"`
	DBURL      string            `env:"DB_URL" required:"true"`
	Debug      bool              `env:"DEBUG" default:"false"`
	Timeout    time.Duration     `env:"TIMEOUT" default:"5s"`
	Threshold  float64           `env:"THRESHOLD" default:"0.75"`
	Features   []string          `env:"FEATURES" default:"a,b,c"`
	Mode       string            `env:"MODE" enum:"dev,prod,test"`
	Email      string            `env:"EMAIL" regex:"^[\\w._%+-]+@[\\w.-]+\\.\\w+$"`
	DynamicEnv map[string]string `dynamic:"true"` // catch-all for unknown envs
}

func main() {
	// Load config from .env
	cfg := config.MustLoad[Config]()

	// Print typed config fields
	fmt.Println("===== Typed Config =====")
	fmt.Printf("Port: %d\n", cfg.Port)
	fmt.Printf("DBURL: %s\n", cfg.DBURL)
	fmt.Printf("Debug: %v\n", cfg.Debug)
	fmt.Printf("Timeout: %v\n", cfg.Timeout)
	fmt.Printf("Threshold: %f\n", cfg.Threshold)
	fmt.Printf("Features: %v\n", cfg.Features)
	fmt.Printf("Mode: %s\n", cfg.Mode)
	fmt.Printf("Email: %s\n", cfg.Email)

	// Print dynamic envs (only app-specific .env variables)
	fmt.Println("\n===== Dynamic Env Vars (app) =====")
	for k, v := range cfg.DynamicEnv {
		fmt.Printf("%s = %s\n", k, v)
	}

	// Print system envs (optional)
	_, systemVars := config.SeparateEnvVars(nil)
	fmt.Println("\n===== System Env Vars =====")
	for k, v := range systemVars {
		fmt.Printf("%s = %s\n", k, v)
	}
}
