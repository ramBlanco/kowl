package tui

import (
	"context"

	"kowl/internal/kube"
)

func startFollow(client *kube.Client, pod kube.Pod, gen int) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	_ = client
	_ = pod
	_ = gen
	return ctx, cancel
}
