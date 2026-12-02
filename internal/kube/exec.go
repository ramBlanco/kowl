package kube

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/client-go/tools/remotecommand"
)

// Container describes a regular pod container and its current status.
type Container struct {
	Name  string
	State string
}

// SelectableContainers returns regular containers in PodSpec order, together
// with their runtime status when the API server has reported one.
func SelectableContainers(pod *corev1.Pod) []Container {
	if pod == nil {
		return nil
	}

	statuses := make(map[string]string, len(pod.Status.ContainerStatuses))
	for _, status := range pod.Status.ContainerStatuses {
		state := "Desconocido"
		switch {
		case status.State.Running != nil:
			state = "Running"
		case status.State.Waiting != nil:
			state = "Waiting"
		case status.State.Terminated != nil:
			state = "Terminated"
		}
		statuses[status.Name] = state
	}

	containers := make([]Container, 0, len(pod.Spec.Containers))
	for _, container := range pod.Spec.Containers {
		state, ok := statuses[container.Name]
		if !ok {
			state = "Desconocido"
		}
		containers = append(containers, Container{Name: container.Name, State: state})
	}
	return containers
}

// ValidateExecTarget verifies that a pod and regular container are available
// for an interactive exec session.
func ValidateExecTarget(pod *corev1.Pod, container string) error {
	if pod == nil {
		return fmt.Errorf("pod inexistente")
	}
	if pod.DeletionTimestamp != nil {
		return fmt.Errorf("el pod está siendo eliminado")
	}
	if pod.Status.Phase != corev1.PodRunning {
		return fmt.Errorf("el pod no está Running (estado: %s)", pod.Status.Phase)
	}

	var selected *corev1.ContainerStatus
	for i := range pod.Status.ContainerStatuses {
		if pod.Status.ContainerStatuses[i].Name == container {
			selected = &pod.Status.ContainerStatuses[i]
			break
		}
	}
	if selected == nil {
		for i := range pod.Spec.Containers {
			if pod.Spec.Containers[i].Name == container {
				return fmt.Errorf("el estado del contenedor %q todavía no está disponible", container)
			}
		}
		return fmt.Errorf("el contenedor %q no existe en el pod", container)
	}
	if selected.State.Running == nil {
		state := "desconocido"
		switch {
		case selected.State.Waiting != nil:
			state = "Waiting"
		case selected.State.Terminated != nil:
			state = "Terminated"
		}
		return fmt.Errorf("el contenedor %q no está Running (estado: %s)", container, state)
	}
	return nil
}

// ExecOptions defines the interactive streams and remote terminal size source.
type ExecOptions struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	Tty    bool
	Size   remotecommand.TerminalSizeQueue
}

// Exec opens a client-go remote command session for /bin/sh in a regular
// container. It uses the client's configured transport and credentials.
func (c *Client) Exec(ctx context.Context, namespace, podName, container string, options ExecOptions) error {
	if options.Stdin == nil || options.Stdout == nil {
		return fmt.Errorf("stdin y stdout son necesarios para una sesión interactiva")
	}
	if err := ctx.Err(); err != nil {
		return describeExecError(err)
	}
	if c.restConfig == nil {
		return fmt.Errorf("configuración de Kubernetes no disponible para exec")
	}
	pod, err := c.Pod(ctx, namespace, podName)
	if err != nil {
		return describeExecError(err)
	}
	if ctx.Err() != nil {
		return describeExecError(ctx.Err())
	}
	if err := ctx.Err(); err != nil {
		return describeExecError(err)
	}
	if err := ValidateExecTarget(pod, container); err != nil {
		return err
	}

	execURL := c.cs.CoreV1().RESTClient().Post().
		Resource("pods").
		Namespace(namespace).
		Name(podName).
		SubResource("exec").
		Param("container", container).
		Param("command", "/bin/sh").
		Param("stdin", "true").
		Param("stdout", "true").
		Param("stderr", "true").
		Param("tty", fmt.Sprint(options.Tty))
	if err := execURL.Error(); err != nil {
		return fmt.Errorf("construyendo solicitud exec: %w", err)
	}

	ws, err := remotecommand.NewWebSocketExecutor(c.restConfig, http.MethodGet, execURL.URL().String())
	if err != nil {
		return fmt.Errorf("configurando WebSocket para exec: %w", err)
	}
	spdy, err := remotecommand.NewSPDYExecutor(c.restConfig, http.MethodPost, execURL.URL())
	if err != nil {
		return fmt.Errorf("configurando SPDY para exec: %w", err)
	}
	executor, err := remotecommand.NewFallbackExecutor(ws, spdy, shouldFallbackToSPDY)
	if err != nil {
		return fmt.Errorf("configurando transporte exec: %w", err)
	}

	err = executor.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:             options.Stdin,
		Stdout:            options.Stdout,
		Stderr:            options.Stderr,
		Tty:               options.Tty,
		TerminalSizeQueue: options.Size,
	})
	if err != nil {
		return describeExecError(err)
	}
	if ctx.Err() != nil {
		return describeExecError(ctx.Err())
	}
	return nil
}

func shouldFallbackToSPDY(err error) bool {
	if err == nil {
		return false
	}
	if statusErr, ok := err.(apierrors.APIStatus); ok {
		code := statusErr.Status().Code
		// RBAC, missing resources, authentication, and command errors are not
		// transport negotiation failures and must not trigger a retry.
		return code == 0 || code == http.StatusUpgradeRequired || code >= http.StatusInternalServerError
	}
	if apierrors.IsUnauthorized(err) || apierrors.IsForbidden(err) ||
		apierrors.IsNotFound(err) || apierrors.IsBadRequest(err) ||
		apierrors.IsInvalid(err) || apierrors.IsMethodNotSupported(err) {
		return false
	}
	return true
}

func describeExecError(err error) error {
	switch {
	case err == nil:
		return nil
	case apierrors.IsNotFound(err):
		return fmt.Errorf("el pod o contenedor ya no existe")
	case apierrors.IsBadRequest(err):
		return fmt.Errorf("el API Server rechazó exec; verificá el contenedor Running y la disponibilidad de /bin/sh")
	case apierrors.IsForbidden(err):
		return fmt.Errorf("permisos insuficientes para ejecutar comandos en el pod (pods/exec)")
	case apierrors.IsUnauthorized(err):
		return fmt.Errorf("autenticación rechazada por el cluster")
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("se agotó el tiempo de espera al abrir la terminal")
	case errors.Is(err, context.Canceled):
		return fmt.Errorf("sesión exec cancelada")
	default:
		return fmt.Errorf("no se pudo abrir la terminal; verificá que el contenedor tenga /bin/sh y que el API Server permita pods/exec")
	}
}
