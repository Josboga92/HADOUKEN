# Agente Hadoken

Dashboard web de cotizaciones y métricas de mercado, con Angular en el frontend,
Go en el backend y SQLite para eventos y series locales.

## Stack

- **Backend:** Go 1.27+, servidor HTTP REST, autenticación por cookie (bcrypt), almacenamiento SQLite
- **Frontend:** Angular 22, SCSS, gráficos SVG, servicios HTTP con credenciales
- **APIs de mercado:** CoinGecko (cripto, primario), Binance (cripto, respaldo automático), Frankfurter (tipos de cambio FX)

## Alcance y límites

- La fuente cripto consulta CoinGecko API gratuita y, en caso de fallo o rate limit, usa automáticamente Binance como respaldo.
- La sincronización cripto está configurada cada 60 segundos.
- Los pares FX se consultan con frecuencia diaria a través de Frankfurter.
- Los gráficos muestran el historial local acumulado y la tendencia del proveedor.
- Los datos son informativos: no son asesoramiento financiero.

## Requisitos

- Go 1.24 o superior
- Node.js LTS y npm

## Configuración local

1. Copiá `.env.example` como `.env`.
2. Configurá las variables en `.env` (ver ejemplo).
3. Instalá dependencias del frontend:

   ```powershell
   Set-Location frontend
   npm install
   ```

4. Iniciá el backend:

   ```powershell
   Set-Location backend
   go run ./cmd/server/
   ```

5. Iniciá Angular:

   ```powershell
   Set-Location frontend
   npm start
   ```

   Abrí `http://localhost:4200`.

## Acceso

- **URL:** http://127.0.0.1:8080/
- **Usuario:** `JOS`
- **Contraseña:** `BOGA`

> ⚠️ Estas credenciales son solo para desarrollo local. No las uses en producción.

## Registro

SQLite conserva eventos de autenticación, sincronización, cotizaciones y pares FX.
Las API keys, contraseñas y cookies nunca se registran.
