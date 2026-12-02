<img width="1408" height="768" alt="Kowl_8qu4e8qu4e8qu4e8" src="https://github.com/user-attachments/assets/17272312-3753-4f14-a372-70e80d8a495b" />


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

### Instalación rápida en Linux o macOS

El instalador descarga la última release compatible con tu sistema y
arquitectura, comprueba el SHA-256 publicado y la instala en `~/.local/bin`
sin requerir `sudo`:

```sh
curl --proto '=https' --tlsv1.2 -fsSLo install.sh \
  https://raw.githubusercontent.com/ramBlanco/kowl/master/install.sh
less install.sh
sh install.sh
```

También podés ejecutar el script directamente después de revisarlo:

```sh
curl --proto '=https' --tlsv1.2 -fsSL \
  https://raw.githubusercontent.com/ramBlanco/kowl/master/install.sh | sh
```

Para instalar una versión o ruta específica:

```sh
sh install.sh --version v0.2.0 --install-dir "$HOME/.local/bin"
```

El instalador solo cubre Linux y macOS. No eleva privilegios; si elegís una
ruta protegida, debes crearla y otorgarle permisos previamente. Los checksums
verifican la integridad del archivo frente al checksum publicado en GitHub,
pero no constituyen una firma criptográfica independiente.

### Instalar desde GitHub Releases

Descargá la última versión desde la sección
[Releases](https://github.com/ramBlanco/kowl/releases) del
repositorio. En **Assets**, elegí el archivo que corresponda a tu sistema:

| Sistema | Archivo |
| --- | --- |
| Linux x86-64 | `kowl_<versión>_linux_amd64.tar.gz` |
| Linux ARM64 | `kowl_<versión>_linux_arm64.tar.gz` |
| macOS Intel | `kowl_<versión>_darwin_amd64.tar.gz` |
| macOS Apple Silicon | `kowl_<versión>_darwin_arm64.tar.gz` |
| Windows x86-64 | `kowl_<versión>_windows_amd64.tar.gz` |

Reemplazá `<versión>` por la etiqueta de la release, por ejemplo
`v0.1.0`. El archivo `checksums.txt` contiene las sumas SHA-256 de los
paquetes para verificar la descarga.

En Linux o macOS, descomprimí el paquete y ejecutá el binario:

```sh
tar -xzf kowl_v0.1.0_linux_amd64.tar.gz
chmod +x kowl_v0.1.0_linux_amd64
./kowl_v0.1.0_linux_amd64
```

En macOS Apple Silicon usá el paquete `darwin_arm64`; en Mac Intel,
`darwin_amd64`. En Windows, extraé el `.tar.gz` con una herramienta
compatible y ejecutá el archivo `.exe` desde PowerShell o CMD.

La aplicación usa el `kubeconfig` habitual (`$KUBECONFIG` o
`~/.kube/config`). También podés indicar el archivo, contexto o namespace
explícitamente:

```sh
./kowl_v0.1.0_linux_amd64 \
  --kubeconfig ~/.kube/config \
  --cluster NOMBRE_DEL_CONTEXTO \
  --namespace default
```

Consultá las opciones disponibles con `./kowl_v0.1.0_linux_amd64 --help`.

### Ejecutar desde el código fuente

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
