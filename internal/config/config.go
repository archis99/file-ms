package config

import "os"

type Config struct {
	Port string
	DatabaseURL string
	AWSRegion   string
	S3Bucket    string
	S3Endpoint  string 
}

func Load() *Config {
	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	return &Config{
		Port: port,
		DatabaseURL: getEnv("DATABASE_URL", "host=localhost port=5432 user=postgres password='' dbname=postgres sslmode=disable"),
		AWSRegion:   getEnv("AWS_REGION", "ap-south-1"),
		S3Bucket:    getEnv("S3_BUCKET", ""),
		S3Endpoint: getEnv("S3_ENDPOINT", ""),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}