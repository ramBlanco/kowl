package kube

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/duration"
)

func (client *Client) DescribePod(ctx context.Context, namespace, name string) (string, error) {
	pod, err := client.cs.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("obteniendo pod: %w", err)
	}
	events, err := client.cs.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("involvedObject.kind=Pod,involvedObject.name=%s", name),
	})
	if err != nil {
		return "", fmt.Errorf("listando ebentos: %w", err)
	}

	return describe(pod, events.Items), nil
}

func describe(p *corev1.Pod, events []corev1.Event) string {
	var builder strings.Builder
	kv := func(k, v string) {
		fmt.Fprintf(&builder, "%-14s %s\n", k+":", v)
	}

	kv("Name", p.Name)
	kv("Namespace", p.Namespace)
	kv("Node", orDash(p.Spec.NodeName))

	if p.Status.StartTime != nil {
		kv("Started", p.Status.StartTime.Format("2006-01-02 15:04:05 MST"))
	}

	kv("Status", string(p.Status.Phase))
	kv("IP", orDash(p.Status.PodIP))

	if ref := metav1.GetControllerOf(p); ref != nil {
		kv("Controled By", ref.Kind+"/"+ref.Name)
	}

	kv("Service Acct", orDash(p.Spec.ServiceAccountName))

	builder.WriteString("Labels:\n")
	writeSorted(&builder, p.Labels)

	builder.WriteString("\nContainers:\n")
	statuses := map[string]corev1.ContainerStatus{}
	for _, status := range p.Status.ContainerStatuses {
		statuses[status.Name] = status
	}

	for _, ct := range p.Spec.Containers {
		fmt.Fprintf(&builder, "  %s:\n", ct.Name)
		fmt.Fprintf(&builder, "    Image: %s\n", ct.Image)
		if status, ok := statuses[ct.Name]; ok {
			fmt.Fprintf(&builder, "    State: %s\n", containerState(status.State))
			fmt.Fprintf(&builder, "    Ready: %t\n", status.Ready)
			fmt.Fprintf(&builder, "    Restarts: %d\n", status.RestartCount)
		}

		for _, port := range ct.Ports {
			fmt.Fprintf(&builder, "   Port:  %d/%s\n", port.ContainerPort, port.Protocol)
		}
		if resource := resourceLine(ct.Resources); resource != "" {
			fmt.Fprintf(&builder, "   Resources: %s\n", resource)
		}
	}

	builder.WriteString("\nConditions:\n")
	for _, cond := range p.Status.Conditions {
		fmt.Fprintf(&builder, " %-18s %s\n", cond.Type, cond.Status)
	}

	builder.WriteString("\nEvents:\n")
	if len(events) == 0 {
		builder.WriteString("  <none>\n")
	}

	sort.Slice(events, func(i, j int) bool {
		return eventTime(events[i]).Before(eventTime(events[j]))
	})

	for _, ev := range events {
		age := duration.HumanDuration(time.Since(eventTime(ev)))
		fmt.Fprintf(&builder, "  %-8s %-8s %-20s %s\n", ev.Type, age, ev.Reason, strings.TrimSpace(ev.Message))
	}

	return builder.String()
}

func eventTime(ev corev1.Event) time.Time {
	if !ev.LastTimestamp.IsZero() {
		return ev.LastTimestamp.Time
	}

	if !ev.EventTime.IsZero() {
		return ev.EventTime.Time
	}

	return ev.CreationTimestamp.Time
}

func containerState(state corev1.ContainerState) string {
	switch {
	case state.Running != nil:
		return "Running"
	case state.Waiting != nil:
		return "Waiting (" + state.Waiting.Reason + ")"
	case state.Terminated != nil:
		return fmt.Sprintf("Terminated (%s, exit %d)", state.Terminated.Reason, state.Terminated.ExitCode)
	}

	return "-"
}

func resourceLine(r corev1.ResourceRequirements) string {
	var parts []string
	if q := r.Requests.Cpu(); !q.IsZero() {
		parts = append(parts, "cpu req"+q.String())
	}
	if q := r.Requests.Memory(); !q.IsZero() {
		parts = append(parts, "mem req"+q.String())
	}
	if q := r.Limits.Cpu(); !q.IsZero() {
		parts = append(parts, "cpu lim"+q.String())
	}
	if q := r.Limits.Memory(); !q.IsZero() {
		parts = append(parts, "mem lim"+q.String())
	}
	return strings.Join(parts, ", ")
}

func writeSorted(builder *strings.Builder, m map[string]string) {
	if len(m) == 0 {
		builder.WriteString("  <none>\n")
		return
	}
	keys := make([]string, 0, len(m))

	for k := range m {
		keys = append(keys, k)
	}

	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(builder, "  %s=%s\n", k, m[k])
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}

	return s
}
