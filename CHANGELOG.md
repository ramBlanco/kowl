# Changelog

Los cambios importantes de kowl se documentan en este archivo.

## [v0.3.1] - 2026-12-02

### Corregido

- SIGWINCH ahora se registra únicamente en Unix mediante un archivo específico de plataforma. En Windows, donde esa señal no existe, el exec conserva el tamaño inicial del terminal.

## [v0.3.0] - 2026-12-02

### Añadido

- Terminal interactiva `/bin/sh` para pods desde `e`, con selección de
  contenedor, conexión client-go WebSocket/SPDY y permisos RBAC `pods/exec`.

## [v0.2.0] - 2026-12-01

### Añadido

- Opción `--version` para mostrar la versión de la aplicación.
- Versión visible en el encabezado de la TUI.
- Inyección automática de la versión desde el tag al compilar releases con
  GitHub Actions.
- Mascota de búho en caracteres en el encabezado de la vista de pods.
- Colores de la TUI alineados con la identidad visual de KOWL definida en
  `STYLE.md`.

## [v0.1.0] - 2026-12-01

Primera versión publicable de kowl.

### Añadido

- TUI interactiva en español para listar pods y navegar por ellos.
- Filtros de namespace y selección de contextos desde el `kubeconfig`.
- Identificación y prioridad de clusters EKS, con nombre y región.
- Detección y soporte de contextos k3d locales.
- Vista detallada del pod con contenedores, condiciones y eventos.
- Consulta de las últimas 500 líneas de logs y seguimiento en vivo.
- Refresco de la lista, mensajes de carga y navegación por teclado.
- Workflow de GitHub Actions para probar, compilar y publicar releases
  al enviar etiquetas `v*`.
- Binarios de release para Linux, macOS y Windows, además de checksums
  SHA-256.

### Corregido

- Formato de la información de pods, contenedores y eventos.
- Compilación y análisis estático del proyecto.
