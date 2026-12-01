# kowl

**kowl** es una herramienta de terminal (TUI) escrita en Go para
explorar pods de Kubernetes, consultar sus logs y visualizar información
detallada de cada pod. Incluye selección de namespaces y clusters, con
detección de clusters de Amazon EKS y soporte para clusters locales k3d.

## Características

-   Listado y navegación de pods.
-   Consulta de logs de un pod (hasta las últimas 500 líneas por
    contenedor).
-   Seguimiento de logs en vivo (*follow*).
-   Vista detallada de un pod: datos generales, contenedores,
    condiciones y eventos.
-   Selección de namespace.
-   Selección de cluster desde el `kubeconfig`, priorizando clusters EKS
    e identificándolos por nombre y región, y contextos k3d locales.
-   Refresco de la información.
-   Interfaz de terminal construida con [Bubble
    Tea](https://github.com/charmbracelet/bubbletea).

## Requisitos

-   Go **1.27.3 o superior** (según la versión indicada en el proyecto).
-   Una terminal interactiva (TTY).
-   Acceso a un cluster de Kubernetes mediante el `kubeconfig`.
-   Para clusters EKS:
    -   AWS CLI instalada.
    -   Sesión de AWS activa mediante `aws sso login` o la variable
        `AWS_PROFILE`.
    -   Permisos necesarios para acceder al cluster y consultar sus
        recursos.

## Uso

Ejecutá el programa desde una terminal interactiva. La aplicación
permite navegar entre pods, consultar sus logs y abrir la descripción de
un pod utilizando los atajos de teclado indicados a continuación.

El programa se compila y ejecuta con `go run .` o `go build -o kowl .`.
Acepta `--kubeconfig`, `--cluster` y `--namespace` (`-n`). Para usar un
cluster local de k3d, incorporá su contexto al `kubeconfig` habitual con
`k3d kubeconfig merge <nombre> --kubeconfig-switch-context`; después
elegilo con `c` en la TUI o pasalo en `--cluster`.

## Funcionalidades y atajos de teclado

### Vista de pods

  -----------------------------------------------------------------------
  Tecla                               Acción
  ----------------------------------- -----------------------------------
  `↑` / `↓`                           Mover la selección.

  `l`                                 Mostrar los logs del pod
                                      seleccionado (últimas 500 líneas
                                      por contenedor).

  `d`                                 Mostrar el detalle del pod: datos,
                                      contenedores, condiciones y
                                      eventos.

  `n`                                 Abrir el selector de namespace.

  `c`                                 Abrir el selector de cluster del
                                      `kubeconfig` (EKS primero, luego
                                      k3d local; muestra nombre y región
                                      para EKS).

  `r`                                 Refrescar la información.

  `q`                                 Salir.
  -----------------------------------------------------------------------

### Selectores

  Tecla       Acción
  ----------- ---------------------------
  `↑` / `↓`   Moverse por las opciones.
  `/`         Filtrar opciones.
  `Enter`     Elegir una opción.
  `Esc`       Volver.

### Vista de logs y descripción

  -----------------------------------------------------------------------
  Tecla                               Acción
  ----------------------------------- -----------------------------------
  `↑` / `↓`                           Desplazarse por las líneas.

  `PgUp` / `PgDn`                     Desplazarse por páginas. Las líneas
                                      largas se ajustan al ancho de la
                                      ventana (*wrap*).

  `r`                                 Recargar. En logs corta el
                                      seguimiento y vuelve a traer las
                                      últimas líneas.

  `f`                                 Seguir logs en vivo (*follow*) o
                                      detener el seguimiento.

  `Esc` / `q`                         Volver a la vista de pods.
  -----------------------------------------------------------------------

### Atajo global

  Tecla      Acción
  ---------- -------------------------
  `Ctrl+C`   Salir de la aplicación.

## Estructura del proyecto

``` text
.
├── main.go
└── internal/
    ├── kube/
    │   ├── client.go
    │   ├── clusters.go
    │   ├── pods.go
    │   ├── namespaces.go
    │   ├── logs.go
    │   └── describe.go
    └── tui/
        ├── model.go
        ├── messages.go
        ├── commands.go
        ├── keys.go
        ├── follow.go
        ├── picker.go
        ├── layout.go
        └── styles.go
```

### Responsabilidades principales

  -----------------------------------------------------------------------
  Archivo                             Responsabilidad
  ----------------------------------- -----------------------------------
  `main.go`                           Flags y arranque del programa.

  `internal/kube/client.go`           Acceso al cluster mediante
                                      `client-go`, sin dependencias de
                                      UI. Define `Client` y `NewClient`.

  `internal/kube/clusters.go`         `ClusterInfo` y listado/detección
                                      de clusters EKS, nombre y región.

  `internal/kube/pods.go`             Modelo `Pod` y función `ListPods`.

  `internal/kube/namespaces.go`       Operaciones de namespaces.

  `internal/kube/logs.go`             Obtención de logs de pods y
                                      seguimiento (`PodLogs`,
                                      `FollowLogs`).

  `internal/kube/describe.go`         Descripción de pods y helpers de
                                      formato (`DescribePod`).

  `internal/tui/model.go`             Modelo principal de Bubble Tea:
                                      `Model`, `New`, `Init`, `Update` y
                                      `View`.

  `internal/tui/messages.go`          Tipos de mensajes de la interfaz.

  `internal/tui/commands.go`          Comandos asíncronos de Bubble Tea,
                                      con timeout, carga y cambio de
                                      cluster.

  `internal/tui/keys.go`              Manejo de teclas por vista.

  `internal/tui/follow.go`            Seguimiento de logs: inicio,
                                      detención y espera de líneas.

  `internal/tui/picker.go`            Selectores de namespace y cluster.

  `internal/tui/layout.go`            Filas de la tabla y tamaños
                                      (`setPods`, `resize`).

  `internal/tui/styles.go`            Estilos de la interfaz con Lip
                                      Gloss.
  -----------------------------------------------------------------------

## Arquitectura de la TUI

La interfaz sigue la arquitectura Elm utilizada por Bubble Tea:

``` text
Init() → Update(msg) → View()
```

-   **`Init()`** inicializa el modelo y las operaciones iniciales.
-   **`Update(msg)`** procesa mensajes y actualiza el estado de la
    aplicación.
-   **`View()`** renderiza la interfaz a partir del estado actual.

La lógica de acceso a Kubernetes se mantiene separada de la interfaz
dentro de `internal/kube`, mientras que `internal/tui` concentra el
estado, los mensajes, los comandos y la presentación.

## Convención de desarrollo

Se utiliza **un archivo por responsabilidad** dentro de cada paquete. Se
crea un archivo nuevo cuando aparece una responsabilidad que no encaja
en los existentes.
