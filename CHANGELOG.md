# Changelog

Los cambios importantes de kowl se documentan en este archivo.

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

[v0.1.0]: https://github.com/
