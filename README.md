# Agente Hadoken

Dashboard web de cotizaciones y métricas de mercado, con Angular en el frontend,
Go en el backend y SQLite para eventos y series locales. El MVP consulta
CoinGecko Pro para cripto y Frankfurter para los principales pares FX diarios.

## Alcance y límites

- La fuente cripto consulta páginas de mercado de CoinGecko Pro y permite
  paginación; la cantidad disponible depende del plan y sus cuotas.
- La sincronización cripto está configurada cada 60 segundos. La cobertura de
  todos los activos puede requerir muchas solicitudes y consumir créditos del
  proveedor. Revisá tu plan antes de habilitar `COINGECKO_MAX_PAGES=0`
  (todas las páginas); un valor positivo limita la cantidad de páginas.
- Los pares FX se consultan con frecuencia diaria, no en tiempo real.
- Los gráficos muestran la serie de siete días informada por la fuente y el
  historial local que se acumula desde que se inicia este servicio.
- Los datos son informativos: no son asesoramiento financiero ni una
  recomendación para invertir. El proyecto no ejecuta operaciones.

## Requisitos

- Go 1.24 o superior.
- Node.js LTS y npm compatibles con la versión de Angular instalada.
- Una API key de CoinGecko Pro. No se envía al navegador.

## Configuración local

1. Copiá `.env.example` como `.env`.
2. Completá `COINGECKO_API_KEY` con una clave local de CoinGecko Pro. No la
   publiques ni la agregues a Git.
3. La configuración local inicial crea el acceso `JOS` / `BOGA` solo para
   desarrollo en `127.0.0.1`. Esa contraseña es débil y no debe usarse en un
   servidor accesible desde Internet.
4. Instalá las dependencias del frontend:

   ```powershell
   Set-Location frontend
   npm install
   ```

5. Iniciá el backend desde otra terminal:

   ```powershell
   Set-Location backend
   go mod tidy
   go run ./cmd/server
   ```

6. Iniciá Angular:

   ```powershell
   Set-Location frontend
   npm start
   ```

   Abrí `http://localhost:4200`. El proxy de desarrollo envía `/api` al backend.

## Acceso desde Internet

No se debe exponer `JOS` / `BOGA`. Para un despliegue público usá una contraseña
fuerte, configura `PUBLIC_ACCESS=true`, `COOKIE_SECURE=true` detrás de HTTPS y
elige una dirección de bind adecuada. El backend se niega a iniciar con una
contraseña débil en modo público. No publiques el servicio directamente sin TLS.

## Registro

SQLite conserva eventos de autenticación y sincronización, cotizaciones,
historial local y pares FX. La API key, las contraseñas y las cookies nunca se
registran. La retención del historial se configura con
`HISTORY_RETENTION_DAYS`.
