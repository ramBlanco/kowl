package kube

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
	"sync"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ultimas lineas del contenedor del pod
func (client *Client) PodLogs(ctx context.Context, namespace, name string, tailLines int64) (string, error) {
	pod, err := client.cs.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("obteniendo pod: %w", err)
	}

	var builder strings.Builder

	multi := len(pod.Spec.Containers) > 1
	for _, ct := range pod.Spec.Containers {
		if multi {
			fmt.Fprintf(&builder, "==> %s <==\n", ct.Name)
		}

		stream, err := client.cs.CoreV1().Pods(namespace).
			GetLogs(name, &corev1.PodLogOptions{Container: ct.Name, TailLines: &tailLines}).
			Stream(ctx)

		if err != nil {
			fmt.Fprintf(&builder, "(error: %v)\n", err)
			continue
		}

		data, err := io.ReadAll(stream)
		stream.Close()
		if err != nil {
			return "", fmt.Errorf("leyendo logs de %s: %w", ct.Name, err)
		}

		builder.Write(data)
		if len(data) > 0 && data[len(data)-1] != '\n' {
			builder.WriteByte('\n')
		}
	}

	return builder.String(), nil
}

// followLogs sigue los logs de todos los contenedores del pod hasta que ctx se cancele o terminen los stream.
func (client *Client) FollowLogs(ctx context.Context, namespace, name string, tailLines int64) (<-chan string, error) {
	pod, err := client.cs.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("obteniendo pod: %w", err)
	}

	multi := len(pod.Spec.Containers) > 1
	out := make(chan string, 256)
	var wg sync.WaitGroup
	var firstErr error
	opened := 0

	for _, ct := range pod.Spec.Containers {
		stream, err := client.cs.CoreV1().Pods(namespace).
			GetLogs(name, &corev1.PodLogOptions{Container: ct.Name, TailLines: &tailLines, Follow: true}).
			Stream(ctx)

		if err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("logs de %s: %w", ct.Name, err)
			}

			out <- fmt.Sprintf("(error en %s: %v)", ct.Name, err)
			continue
		}

		opened++
		wg.Add(1)

		go func(container string, rc io.ReadCloser) {
			defer wg.Done()
			defer rc.Close()

			sc := bufio.NewScanner(rc)
			sc.Buffer(make([]byte, 64*1024), 1024*1024)

			for sc.Scan() {
				line := sc.Text()
				if multi {
					line = "[" + container + "]" + line
				}
				select {
				case out <- line:
				case <-ctx.Done():
					return
				}
			}
		}(ct.Name, stream)
	}

	if opened == 0 {
		return nil, firstErr
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out, nil
}
