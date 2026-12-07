@echo off
rem Las credenciales y la configuración se leen del archivo .env de la raíz
rem (copiá .env.example como .env y definí APP_PASSWORD).
echo Iniciando backend Agente Hadoken en http://127.0.0.1:8080
go run ./cmd/server/
