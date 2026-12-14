# Changelog

Los cambios importantes de kowl se documentan en este archivo.

## [v0.3.3] - 2026-12-14

### Cambiado

- Los perfiles AWS SSO que referencian una sesión compartida mediante
  `sso_session` utilizan `aws sso login --sso-session <sesión>`. Esto permite
  cambiar entre perfiles de la organización sin repetir el inicio de sesión.
- Se reconoce la metadata `sso_auto_populated = true` generada en perfiles SSO
  por AWS CLI.

## [v0.3.2] - 2026-12-12

### Añadido

- Selector de perfiles AWS desde la TUI mediante la tecla `a`.
- Validación de la sesión AWS con `aws sts get-caller-identity`.
- Inicio interactivo de AWS SSO cuando la sesión del perfil seleccionado no
  está disponible.
- Descubrimiento y selección de clusters EKS utilizando el perfil AWS elegido.
- Acceso a EKS mediante un kubeconfig temporal y privado de Kowl, usando
  `aws eks get-token --profile`, sin modificar el kubeconfig habitual ni su
  `current-context`.
- Limpieza del kubeconfig temporal al cambiar de cluster o cerrar la aplicación.
- Pruebas unitarias para perfiles AWS, kubeconfig temporal y transiciones del
  perfil seleccionado en la TUI.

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
