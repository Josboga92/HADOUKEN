package config

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	BindAddress        string
	User               string
	Password           string
	CookieSecure       bool
	DatabasePath       string
	CoinGeckoAPIKey    string
	CoinGeckoAPIBase   string
	CoinGeckoMaxPages  int
	MarketRefresh      time.Duration
	HistoryRetention   time.Duration
	FrankfurterAPIBase string
}

func Load() (Config, error) {
	_ = godotenv.Load("../.env", ".env")

	cfg := Config{
		BindAddress:        env("PORT", env("APP_BIND_ADDR", "127.0.0.1:8080")),
		User:               env("APP_USER", "JOS"),
		Password:           env("APP_PASSWORD", "Riu79$$"),
		CookieSecure:       strings.EqualFold(env("COOKIE_SECURE", "false"), "true"),
		DatabasePath:       env("DATABASE_PATH", "../data/market.db"),
		CoinGeckoAPIKey:    strings.TrimSpace(os.Getenv("COINGECKO_API_KEY")),
		CoinGeckoAPIBase:   strings.TrimRight(env("COINGECKO_API_BASE", "https://api.coingecko.com/api/v3"), "/"),
		FrankfurterAPIBase: strings.TrimRight(env("FRANKFURTER_API_BASE", "https://api.frankfurter.app"), "/"),
	}
	if cfg.Password == "" {
		return Config{}, fmt.Errorf("APP_PASSWORD no está configurada; define el acceso local en el archivo .env")
	}
	if cfg.User == "" {
		return Config{}, fmt.Errorf("APP_USER no puede estar vacío")
	}

	maxPages, err := positiveOrZeroInt("COINGECKO_MAX_PAGES", 0)
	if err != nil {
		return Config{}, err
	}
	cfg.CoinGeckoMaxPages = maxPages

	refreshSeconds, err := positiveInt("MARKET_REFRESH_SECONDS", 60)
	if err != nil {
		return Config{}, err
	}
	if refreshSeconds < 60 {
		return Config{}, fmt.Errorf("MARKET_REFRESH_SECONDS debe ser al menos 60 para respetar la cuota del proveedor")
	}
	cfg.MarketRefresh = time.Duration(refreshSeconds) * time.Second

	retentionDays, err := positiveInt("HISTORY_RETENTION_DAYS", 14)
	if err != nil {
		return Config{}, err
	}
	cfg.HistoryRetention = time.Duration(retentionDays) * 24 * time.Hour

	if !isLoopback(cfg.BindAddress) {
		publicAccess := strings.EqualFold(env("PUBLIC_ACCESS", "false"), "true")
		if !publicAccess {
			return Config{}, fmt.Errorf("el bind no local requiere PUBLIC_ACCESS=true")
		}
		if len(cfg.Password) < 16 || strings.EqualFold(cfg.Password, "BOGA") {
			return Config{}, fmt.Errorf("para acceso público APP_PASSWORD debe tener al menos 16 caracteres y no puede ser BOGA")
		}
		if !cfg.CookieSecure {
			return Config{}, fmt.Errorf("para acceso público configura COOKIE_SECURE=true y publica el servicio detrás de HTTPS")
		}
	}

	if err := os.MkdirAll(filepath.Dir(cfg.DatabasePath), 0700); err != nil {
		return Config{}, fmt.Errorf("crear carpeta de base de datos: %w", err)
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func positiveInt(key string, fallback int) (int, error) {
	value := env(key, strconv.Itoa(fallback))
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s debe ser un entero positivo", key)
	}
	return parsed, nil
}

func positiveOrZeroInt(key string, fallback int) (int, error) {
	value := env(key, strconv.Itoa(fallback))
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return 0, fmt.Errorf("%s debe ser cero o un entero positivo", key)
	}
	return parsed, nil
}

func isLoopback(address string) bool {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback())
}
