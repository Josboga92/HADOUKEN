@echo off
set APP_USER=JOS
set APP_PASSWORD=ClaveSegura123!
set COOKIE_SECURE=false
set DATABASE_PATH=../data/market.db
set COINGECKO_API_KEY=
set COINGECKO_MAX_PAGES=0
set MARKET_REFRESH_SECONDS=60
set HISTORY_RETENTION_DAYS=14

echo Iniciando backend Agente Hadoken en http://127.0.0.1:8080
go run ./cmd/server/