package config

type Config struct {
	DBUrl    string `env:"DB_URL"`
	BotToken string `env:"BOT_TOKEN"`
}
