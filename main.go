package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

func main() {
	// Test: Environment variable overrides for nested keys with KeyReplacer
	v := viper.New()

	// Set up key replacer (e.g., dots to underscores)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Set a nested config value
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)

	// Set env var to override
	os.Setenv("DATABASE_HOST", "prod-db.example.com")
	os.Setenv("DATABASE_PORT", "5433")
	v.AutomaticEnv()

	// Also test KeyReplacer with different separator
	v2 := viper.New()
	v2.SetEnvKeyReplacer(strings.NewReplacer(".", "__", "-", "_"))
	v2.SetDefault("app-db.host", "localhost")
	os.Setenv("APP_DB__HOST", "replica.example.com")
	v2.AutomaticEnv()

	fmt.Println("=== Viper Env Override with KeyReplacer ===")
	fmt.Printf("database.host = %s (expected: prod-db.example.com)\n", v.GetString("database.host"))
	fmt.Printf("database.port = %d (expected: 5433)\n", v.GetInt("database.port"))
	fmt.Printf("app-db.host = %s (expected: replica.example.com)\n", v2.GetString("app-db.host"))

	// Verify overrides work correctly
	errors := 0
	if v.GetString("database.host") != "prod-db.example.com" {
		fmt.Println("FAIL: database.host not overridden!")
		errors++
	}
	if v.GetInt("database.port") != 5433 {
		fmt.Println("FAIL: database.port not overridden!")
		errors++
	}
	if v2.GetString("app-db.host") != "replica.example.com" {
		fmt.Println("FAIL: app-db.host not overridden!")
		errors++
	}
	if errors == 0 {
		fmt.Println("\nAll tests passed - env var overrides work correctly with KeyReplacer!")
	}
}
