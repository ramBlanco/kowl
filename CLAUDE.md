kowl is a Go Tui to list a manage kubernetes pods (target: EKS on AWS, k3d local) Module `kowl`. User-facing text is in Spanish. See `README.md` for keybindings and TUI flow.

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

## Identidad visual

Paleta de colores:

  Midnight Navy: #0B1020
  Electric Violet: #8B5CF6
  Neon Cyan: #22D3EE
  Emerald Green: #34D399
  Soft White: #F8FAFC 

Utiliza fondos oscuros como entorno visual principal.

La iluminación debe ser sutil, con toques de neón controlados y degradados suaves. 

Para mas informacion sobre los estilos revisar el STYLE.md