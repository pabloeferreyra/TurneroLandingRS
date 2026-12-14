# Turnero Landing

Sitio comercial independiente de Turnero, una solución de Rincon Software para consultorios y profesionales. Implementado con Go, `net/http`, `html/template`, CSS y JavaScript vanilla; no requiere servicios ni dependencias de ejecución adicionales.

## Estructura

- `cmd/web`: inicio y configuración del servidor HTTP.
- `internal/web/handlers`: renderizado, validación de configuración y health check.
- `internal/web/routes`: rutas y archivos estáticos.
- `web/templates`: layout, página y componentes reutilizables.
- `static`: CSS, JavaScript y favicon.
- `assets.go`: templates y recursos estáticos embebidos en el binario.

## Configuración

| Variable | Descripción | Valor predeterminado |
| --- | --- | --- |
| `PORT` | Puerto HTTP | `8080` |
| `TURNERO_DEMO_URL` | URL absoluta HTTP(S) de la demo | Sin definir |
| `TURNERO_CONTACT_URL` | URL absoluta HTTP(S) para solicitar implementación | Sin definir |
| `TURNERO_HERO_SCREENSHOT_URL` | URL HTTP(S) o ruta `/static/` de una captura real para el Hero | `/static/images/turnero-panel-general.png` |
| `TURNERO_FEATURES_SCREENSHOT_URL` | URL absoluta HTTP(S) de una captura real para Funcionalidades | Sin definir |
| `RINCON_SOFTWARE_URL` | URL absoluta HTTP(S) de Rincon Software | `https://rinconsoftware.cloud` |
| `SITE_URL` | Origen público (sin path) usado para canonical, Open Graph, JSON-LD y sitemap | `https://rinconsoftware.cloud` |
| `BASE_PATH` | Prefijo público cuando se publica bajo un subpath (el proxy debe quitarlo antes de llegar a la app) | vacío (`/`); ej. `/Turnero` |

Las URLs no admiten credenciales. Mientras la demo o el contacto no estén configurados, sus botones se muestran deshabilitados y la página indica explícitamente que el destino está pendiente, para que no parezcan funcionar sin hacerlo. Configurá los destinos definitivos antes de publicar; no se utiliza el dominio de la aplicación productiva como demo ni como dominio de esta landing.

Las capturas deben ser imágenes reales de Turnero. El Hero usa la captura incluida en `static/images/turnero-panel-general.png` de forma predeterminada; sin `TURNERO_FEATURES_SCREENSHOT_URL` la sección de funcionalidades no muestra imagen.

## Desarrollo y verificación

Se requiere Go 1.22 o posterior.

```sh
go run ./cmd/web
gofmt -w assets.go cmd internal
go vet ./...
go test ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid=" -o /tmp/turnero ./cmd/web
```

Abrí `http://localhost:8080/`. El endpoint `GET /health` devuelve `200 OK` y `ok` para comprobaciones de salud.

## Docker y despliegue

```sh
docker build -t turnero-landing .
docker run --rm -p 8080:8080 \
  -e TURNERO_DEMO_URL="https://ejemplo.com/demo" \
  -e TURNERO_CONTACT_URL="https://ejemplo.com/contacto" \
  -e TURNERO_HERO_SCREENSHOT_URL="https://ejemplo.com/capturas/agenda.png" \
  turnero-landing
```

Las URLs del ejemplo son ilustrativas: reemplazalas por destinos reales o dejá las variables sin definir. La imagen multi-stage compila un binario estático y lo ejecuta sin root en `scratch`, sin proxy ni herramientas de desarrollo. Los recursos están embebidos, por lo que no se necesitan volúmenes.

En Dokploy, desplegá el repositorio mediante su Dockerfile, configurá las variables y dirigí Traefik al puerto interno `8080` (o al puerto indicado por `PORT`). Configurá el dominio y TLS en Traefik/Dokploy, y utilizá `/health` para el health check. La aplicación escucha en todas las interfaces y admite una terminación ordenada con SIGTERM.

## SEO

- Canonical, Open Graph, Twitter Cards y JSON-LD (`SoftwareApplication` y `Organization`) se generan en el servidor a partir de `SITE_URL` + `BASE_PATH`. En producción usar `BASE_PATH=/Turnero` para que el canonical sea `https://rinconsoftware.cloud/Turnero/`.
- `GET /sitemap.xml` (público: `https://rinconsoftware.cloud/Turnero/sitemap.xml`) lista solo la URL canónica.
- `og:image` usa la captura del Hero configurada o, si no hay, `static/images/turnero-panel-general.png`.
- Esta app no sirve `robots.txt`. Agregar al `robots.txt` general de `rinconsoftware.cloud` (si ya hay un `User-agent: *`, solo añadir las líneas `Allow`/`Sitemap`):

```
User-agent: *
Allow: /Turnero/
Allow: /Turnero/static/

Sitemap: https://rinconsoftware.cloud/Turnero/sitemap.xml
```