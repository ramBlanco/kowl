package tui

import (
	"kowl/internal/aws"
	"kowl/internal/kube"
)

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

type eksClusterSelectedMsg struct {
	client  *kube.Client
	cleanup func() error
	profile string
	err     error
}

type eksProfileReadyMsg struct {
	profile  string
	items    []item
	clusters []aws.EKSCluster
	err      error
}

type awsProfilesLoadedMsg struct {
	items []item
	err   error
}

type awsProfileValidatedMsg struct {
	profile string
}

type ssoLoginRequiredMsg struct {
	profile string
}

type ssoLoginFinishedMsg struct {
	profile string
	err     error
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

type securityCheckFinishedMsg struct {
	state securityState
	path  string
}
