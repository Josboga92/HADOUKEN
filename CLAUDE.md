# Hadouken · instrucciones para agentes

- Backend Go en `backend/`, frontend Angular 22 (zoneless) en `frontend/`. Ver `README.md` para levantarlo.
- **Toda UI sigue [`DESIGN.md`](DESIGN.md)** (dirección «Claro editorial»). Antes de tocar plantillas o estilos,
  leela y completá su checklist. Solo tokens de `frontend/src/styles/_tokens.scss`; clases base de
  `frontend/src/styles.scss`. Nada de colores literales, emojis, degradados ni Google Fonts.
- Angular sin zone.js: tras cambiar estado en callbacks asíncronos (HTTP, timers) llamá a `this.render()`
  (`markForCheck`), o la vista no se actualiza.
- Textos en español del Paraguay con voseo; números en formato `es-PY`.
- Ramas con nombres de personajes de Street Fighter (`riu`, `ken`, …).
- Pruebas: `go test ./...` en `backend/` y `npx ng test --watch=false` en `frontend/` (Node ≥ 24.15).
