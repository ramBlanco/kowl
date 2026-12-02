package tui

import "kowl/internal/kube"

type podsLoadedMsg struct {
	pods []kube.Pod
	err  error
}

type itemsLoadedMsg struct {
	items []item
	err   error
}

type textLoadedMsg struct {
	content string
	err     error
}

type clusterSwitchedMsg struct {
	client *kube.Client
	err    error
}

type followStartedMsg struct {
	gen int
	ch  <-chan string
	err error
}

type logLinesMsg struct {
	gen    int
	lines  []string
	closed bool
}

type execContainersMsg struct {
	pod        kube.Pod
	containers []kube.Container
	err        error
}

type execFinishedMsg struct {
	err error
}
