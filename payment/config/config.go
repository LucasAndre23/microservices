package config

import (
	"log"
	"os"
)

func get(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("variável de ambiente %s ausente", key)
	}
	return val
}

func GetDataSourceURL() string   { return get("DATA_SOURCE_URL") }
func GetApplicationPort() string { return get("APPLICATION_PORT") }
func GetEnvironment() string     { return get("ENV") }
