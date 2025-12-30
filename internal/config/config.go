package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DeepseekAPIKey      string
	DeepseekModel       string
	ZhipuAPIKey         string
	ZhipuEmbeddingModel string
	ChromaURL           string
	ServerPort          string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	return &Config{
		DeepseekAPIKey:      getEnv("DEEPSEEK_API_KEY", ""),
		DeepseekModel:       getEnv("DEEPSEEK_MODEL", "deepseek-chat"),
		ZhipuAPIKey:         getEnv("ZHIPU_API_KEY", ""),
		ZhipuEmbeddingModel: getEnv("ZHIPU_EMBEDDING_MODEL", "embedding-3"),
		ChromaURL:           getEnv("CHROMA_URL", "http://localhost:8000"),
		ServerPort:          getEnv("SERVER_PORT", ":8081"),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
