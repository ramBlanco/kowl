package kube

import (
	"fmt"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Client struct {
	cs          kubernetes.Interface
	restConfig  *rest.Config
	clusters    []ClusterInfo
	Kubeconfig  string
	Cluster     string
	ClusterInfo ClusterInfo
}

func NewClient(kubeconfig, cluster string) (*Client, error) {
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	if kubeconfig != "" {
		rules.ExplicitPath = kubeconfig
	}

	overrides := &clientcmd.ConfigOverrides{CurrentContext: cluster}
	cc := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, overrides)

	raw, err := cc.RawConfig()
	if err != nil {
		return nil, fmt.Errorf("leyendo kubeconfig: %w", err)
	}
	id := raw.CurrentContext
	if cluster != "" {
		id = cluster
	}

	clusters := clusterInfos(raw)

	restCfg, err := cc.ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("construyendo config del cliente: %w", err)
	}

	cs, err := kubernetes.NewForConfig(restCfg)
	if err != nil {
		return nil, fmt.Errorf("creando clientset: %w", err)
	}

	var selected ClusterInfo
	for _, info := range clusters {
		if info.ID == id {
			selected = info
			break
		}
	}

	return &Client{cs: cs, restConfig: restCfg, clusters: clusters, Kubeconfig: kubeconfig, Cluster: id, ClusterInfo: selected}, nil
}
