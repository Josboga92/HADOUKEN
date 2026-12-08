# Agente Hadoken

Dashboard web de cotizaciones y métricas de mercado, con Angular en el frontend,
Go en el backend y SQLite para eventos y series locales.

## Diseño

La interfaz sigue la guía [`DESIGN.md`](DESIGN.md) (dirección «Claro mercado», evolución de «Claro editorial»): tokens, tipografía,
componentes base, formato de números y checklist para cada PR de UI. Es obligatoria para todo cambio visual.

## Stack

- **Backend:** Go 1.24+, servidor HTTP REST, autenticación por cookie (bcrypt), almacenamiento SQLite
- **Frontend:** Angular 22 (zoneless), SCSS con tokens de diseño, fuentes Inter y Space Grotesk servidas localmente, gráficos SVG
- **APIs de mercado:** CoinGecko (cripto, primario), Binance (cripto, respaldo automático), Frankfurter (tipos de cambio FX), alternative.me (miedo y codicia)

## Alcance y límites

- La fuente cripto consulta CoinGecko (API gratuita, o Pro si hay `COINGECKO_API_KEY`). Si CoinGecko
  corta a mitad de la paginación (rate limit) se conservan las páginas obtenidas; si falla por completo
  se usa Binance como respaldo, que solo actualiza precios de los activos ya conocidos (sin duplicarlos).
- La sincronización cripto está configurada cada 60 segundos.
- Los pares FX se consultan con frecuencia diaria a través de Frankfurter (`https://api.frankfurter.dev/v1`).
- Los gráficos muestran el historial local acumulado y la tendencia del proveedor.
- El índice de miedo y codicia se consulta cada hora en alternative.me (gratuito, con atribución visible).
  La dominancia de BTC y ETH se calcula con las capitalizaciones guardadas.
- **Cuentas propias y favoritos:** con `ALLOW_SIGNUP=true` cualquiera puede crear una cuenta con correo y
  contraseña (bcrypt, 10 a 72 caracteres) y marcar favoritos. La cuenta del `.env` (`APP_USER`) sigue
  funcionando y es la única que ve el registro de eventos. Todavía no hay verificación de correo ni
  recuperación de contraseña (requieren un proveedor de correo).
- En Render (plan free) la base SQLite se borra en cada deploy: por eso `render.yaml` deja
  `ALLOW_SIGNUP=false` hasta contar con disco persistente o una base gestionada.
- Los datos son informativos: no son asesoramiento financiero.

## Requisitos

- Go 1.24 o superior
- Node.js 24.15+ (o 22.22.3+) y npm — lo exige Angular CLI 22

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

- **URL:** http://127.0.0.1:8080/ (backend sirviendo el build) o http://localhost:4200 (`npm start`)
- **Usuario:** el valor de `APP_USER` en `.env` (por defecto `JOS`)
- **Contraseña:** el valor de `APP_PASSWORD` en `.env`. No hay contraseña por defecto: el backend
  no arranca si no está definida.

## Despliegue en Render

El servicio se construye con el `Dockerfile` de la raíz del repositorio. En
Render seleccioná la rama `riu`, la región Virginia y dejá vacío **Root
Directory**; **Dockerfile Path** debe ser `./Dockerfile`. También podés crear
un Blueprint desde `render.yaml`.

Configurá `APP_PASSWORD` como secreto nuevo y único (mínimo 16 caracteres).
`COINGECKO_API_KEY` es opcional; sin ella se usa el respaldo de Binance. No
definas `PORT`: Render lo proporciona y el backend lo escucha automáticamente.
El endpoint de salud es `/healthz`.

El plan Free sirve para probar, pero el servicio se suspende tras 15 minutos
sin tráfico y su sistema de archivos es efímero; el historial SQLite puede
perderse al suspender, reiniciar o volver a desplegar. Para conservarlo, usá
un plan pago con disco persistente montado en `/app/data`.

## Registro

SQLite conserva eventos de autenticación, sincronización, cotizaciones y pares FX.
Las API keys, contraseñas y cookies nunca se registran.
