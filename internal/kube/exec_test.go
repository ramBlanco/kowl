package kube

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	restfake "k8s.io/client-go/rest/fake"
)

func TestSelectableContainersUsesPodSpecOrderAndRuntimeState(t *testing.T) {
	pod := &corev1.Pod{
		Spec: corev1.PodSpec{Containers: []corev1.Container{
			{Name: "app"}, {Name: "sidecar"},
		}},
		Status: corev1.PodStatus{ContainerStatuses: []corev1.ContainerStatus{
			{Name: "sidecar", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{}}},
			{Name: "app", State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}},
		}},
	}

	got := SelectableContainers(pod)
	if len(got) != 2 || got[0] != (Container{Name: "app", State: "Running"}) ||
		got[1] != (Container{Name: "sidecar", State: "Waiting"}) {
		t.Fatalf("SelectableContainers() = %#v", got)
	}
}

func TestValidateExecTarget(t *testing.T) {
	running := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "sample"},
		Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app"}}},
		Status: corev1.PodStatus{
			Phase:             corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{{Name: "app", State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}}},
		},
	}
	if err := ValidateExecTarget(running, "app"); err != nil {
		t.Fatalf("running container rejected: %v", err)
	}

	tests := []struct {
		name      string
		pod       *corev1.Pod
		container string
		want      string
	}{
		{"nil pod", nil, "app", "inexistente"},
		{"pending pod", &corev1.Pod{Status: corev1.PodStatus{Phase: corev1.PodPending}}, "app", "no está Running"},
		{"missing container", running, "missing", "no existe"},
		{"stopped container", &corev1.Pod{
			Spec:   corev1.PodSpec{Containers: []corev1.Container{{Name: "app"}}},
			Status: corev1.PodStatus{Phase: corev1.PodRunning, ContainerStatuses: []corev1.ContainerStatus{{Name: "app", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{}}}}},
		}, "app", "no está Running"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateExecTarget(tt.pod, tt.container)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("ValidateExecTarget() error = %v, want containing %q", err, tt.want)
			}
		})
	}
}

func TestExecChecksContextAndStreamsBeforeClusterRequest(t *testing.T) {
	client := &Client{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := client.Exec(ctx, "default", "missing", "app", ExecOptions{Stdin: strings.NewReader(""), Stdout: io.Discard})
	if err == nil || !strings.Contains(err.Error(), "cancelada") {
		t.Fatalf("Exec() cancelled error = %v", err)
	}

	err = client.Exec(context.Background(), "default", "missing", "app", ExecOptions{})
	if err == nil || !strings.Contains(err.Error(), "stdin y stdout") {
		t.Fatalf("Exec() missing streams error = %v", err)
	}
}

func TestExecReportsMissingPod(t *testing.T) {
	client := &Client{cs: fake.NewSimpleClientset(), restConfig: &rest.Config{Host: "https://example.test"}}
	err := client.Exec(context.Background(), "default", "missing", "app", ExecOptions{
		Stdin:  strings.NewReader(""),
		Stdout: io.Discard,
	})
	if err == nil || !strings.Contains(err.Error(), "pod o contenedor ya no existe") {
		t.Fatalf("Exec() error = %v", err)
	}
}

func TestExecErrorMessagesForRBACAndAuthentication(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"forbidden", apierrors.NewForbidden(schema.GroupResource{Resource: "pods/exec"}, "demo", errors.New("forbidden")), "permisos insuficientes"},
		{"unauthorized", apierrors.NewUnauthorized("denied"), "autenticación rechazada"},
		{"not found", apierrors.NewNotFound(schema.GroupResource{Resource: "pods"}, "demo"), "ya no existe"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := describeExecError(tt.err)
			if got == nil || !strings.Contains(got.Error(), tt.want) {
				t.Fatalf("describeExecError() = %v, want containing %q", got, tt.want)
			}
		})
	}
}

func TestShouldFallbackToSPDYOnlyForTransportFailures(t *testing.T) {
	if shouldFallbackToSPDY(apierrors.NewForbidden(schema.GroupResource{Resource: "pods/exec"}, "demo", errors.New("forbidden"))) {
		t.Fatal("must not retry RBAC denials over SPDY")
	}
	if !shouldFallbackToSPDY(errors.New("websocket: bad handshake")) {
		t.Fatal("should fallback for websocket negotiation errors")
	}
}

func TestExecURLUsesEncodedKubernetesRequestParameters(t *testing.T) {
	restClient := &restfake.RESTClient{
		NegotiatedSerializer: scheme.Codecs.WithoutConversion(),
		VersionedAPIPath:     "/api/v1",
	}
	req := restClient.Post().
		Namespace("default").
		Resource("pods").
		Name("demo").
		SubResource("exec").
		Param("container", "app").
		Param("command", "/bin/sh").
		Param("stdin", "true").
		Param("stdout", "true").
		Param("stderr", "true").
		Param("tty", "true")
	if err := req.Error(); err != nil {
		t.Fatal(err)
	}
	query := req.URL().Query()
	for key, want := range map[string]string{
		"container": "app",
		"command":   "/bin/sh",
		"stdin":     "true",
		"stdout":    "true",
		"stderr":    "true",
		"tty":       "true",
	} {
		if got := query.Get(key); got != want {
			t.Errorf("query %s = %q, want %q", key, got, want)
		}
	}
	if got, want := req.URL().Path, "/api/v1/namespaces/default/pods/demo/exec"; got != want {
		t.Errorf("exec path = %q, want %q", got, want)
	}
}
