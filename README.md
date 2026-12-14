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
-   Terminal interactiva (`exec`) en contenedores de pods mediante
    Kubernetes client-go, sin depender de `kubectl`.
-   Seguimiento de logs en vivo (*follow*).
-   Vista detallada de un pod: datos generales, contenedores,
    condiciones y eventos.
-   Selección de namespace.
-   Selección de cluster desde el `kubeconfig`, priorizando clusters EKS
    e identificándolos por nombre y región, y contextos k3d locales.
-   Selección de perfiles AWS, inicio de sesión SSO si hace falta y
    descubrimiento de clusters EKS asociados al perfil.
-   Acceso a EKS mediante un kubeconfig temporal privado de Kowl, sin
    modificar el kubeconfig habitual del usuario.
-   Refresco de la información.
-   Security Inspector: pantalla inicial para la futura gestión de Kubescape.
-   Interfaz de terminal construida con [Bubble
    Tea](https://github.com/charmbracelet/bubbletea).

## Requisitos

-   Go **1.27.3 o superior** (según la versión indicada en el proyecto).
-   Una terminal interactiva (TTY).
-   Acceso a un cluster de Kubernetes mediante el `kubeconfig`.
-   Para clusters EKS:
    -   AWS CLI instalada y disponible en `PATH`.
    -   Perfiles configurados en `~/.aws/config` o
        `~/.aws/credentials`. Para perfiles SSO, Kowl reutiliza una sesión
        vigente y, si hace falta, inicia la sesión compartida `sso-session`
        configurada por AWS CLI.
    -   Permisos necesarios para acceder al cluster y consultar sus
        recursos.
-   Para usar `exec`, el usuario de Kubernetes debe tener permiso RBAC
    `create` sobre el subrecurso `pods/exec` en el namespace del pod. Kowl
    usa la autenticación y permisos existentes del `kubeconfig`; no solicita
    permisos adicionales.

## Uso

### Instalación rápida en Linux o macOS

El instalador descarga la última release compatible con tu sistema y
arquitectura, comprueba el SHA-256 publicado y la instala en `~/.local/bin`
sin requerir `sudo`:

```sh
curl -fsSL https://raw.githubusercontent.com/ramBlanco/kowl/main/install.sh | sh
```

Para instalar una versión o ruta específica:

```sh
curl -fsSL https://raw.githubusercontent.com/ramBlanco/kowl/main/install.sh \
  | sh -s -- --version v0.2.0 --install-dir "$HOME/.local/bin"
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

Para acceder a EKS desde Kowl, presioná `a`, elegí un perfil AWS y luego
un cluster. Kowl valida la sesión existente; si no está disponible y el
perfil referencia una sección `[sso-session ...]`, ejecuta
`aws sso login --sso-session <sesión>` en la terminal. Así todos los perfiles
de la organización que compartan la sesión quedan disponibles sin repetir el
inicio de sesión. Para perfiles SSO antiguos mantiene
`aws sso login --profile <perfil>`.
La región se toma de la configuración del perfil. El acceso al EKS usa un
kubeconfig temporal con permisos restringidos, que Kowl elimina al cerrar
normalmente. No se modifica `~/.kube/config` ni su `current-context`.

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

  `e`                                 Abrir una terminal `/bin/sh` en un
                                      contenedor del pod. Si hay varios,
                                      elegir uno Running con flechas y Enter.

  `n`                                 Abrir el selector de namespace.

   `c`                                 Abrir el selector de cluster del
                                       `kubeconfig` (EKS primero, luego
                                       k3d local; muestra nombre y región
                                       para EKS).

   `a`                                 Seleccionar perfil AWS, autenticarse
                                       con SSO si hace falta y elegir un EKS.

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

### Terminal interactiva (Exec)

Presioná `e` en la vista de pods. Un pod con un solo contenedor Running lo
selecciona automáticamente; si tiene varios, Kowl muestra nombre y estado
para elegir con `↑`/`↓` y `Enter`. `Esc` cancela el selector. La sesión se
ejecuta directamente contra Kubernetes y vuelve a la interfaz cuando termina
el shell. La cabecera de la terminal indica los atajos: `Ctrl+D` termina
`/bin/sh`; `Ctrl+C` se envía al proceso remoto y normalmente interrumpe el
proceso activo.

El contenedor debe estar Running y disponer de `/bin/sh`. Imágenes distroless
o mínimas sin ese shell no permiten abrir la terminal; Kowl no instala ni
modifica herramientas dentro del contenedor.

La sesión requiere una terminal local interactiva (TTY); el terminal se pone
temporalmente en modo raw y se restaura al regresar a Kowl. El tamaño se
actualiza cuando cambia la ventana. Para salir del shell y volver a Kowl,
usá `Ctrl+D` (o escribí `exit`).

### Atajo global

  Tecla      Acción
  ---------- -------------------------
  `Ctrl+C`   Salir de la aplicación.

### Security Inspector

Desde la vista de pods, presioná `s` para abrir Security Inspector. Esta fase
incluye únicamente la pantalla inicial y navegación; la integración,
descarga y verificación de Kubescape quedan para una fase posterior. `r`
actualiza el estado de presentación y `Esc` regresa a pods.

La pantalla informa que Kubescape no está instalado, muestra la versión
objetivo de diseño (`v4.0.19`) y deja explícito que los artefactos de seguridad
no están inicializados. No descarga dependencias ni ejecuta análisis.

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
    │   ├── exec.go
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
