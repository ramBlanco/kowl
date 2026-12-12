package kube

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
	"kowl/internal/aws"
)

// NewEKSClient creates a client using an isolated temporary kubeconfig.
// The returned cleanup function must be called when the client is no longer used.
func NewEKSClient(cluster aws.EKSCluster, profile string) (*Client, func() error, error) {
	if cluster.Name == "" || cluster.Endpoint == "" || cluster.CertificateAuthority == "" || profile == "" {
		return nil, nil, fmt.Errorf("datos incompletos para crear acceso al cluster EKS")
	}
	if _, err := exec.LookPath("aws"); err != nil {
		return nil, nil, fmt.Errorf("no se encontró AWS CLI en PATH: %w", err)
	}
	dir, err := os.MkdirTemp("", "kowl-eks-*")
	if err != nil {
		return nil, nil, fmt.Errorf("creando directorio temporal: %w", err)
	}
	if err := os.Chmod(dir, 0700); err != nil {
		_ = os.RemoveAll(dir)
		return nil, nil, fmt.Errorf("protegiendo directorio temporal: %w", err)
	}
	path := filepath.Join(dir, "config")
	contextName := cluster.Name
	userName := "aws-" + profile
	raw := clientcmdapi.NewConfig()
	raw.Clusters[cluster.Name] = &clientcmdapi.Cluster{
		Server:                   cluster.Endpoint,
		CertificateAuthorityData: mustDecodeBase64(cluster.CertificateAuthority),
	}
	raw.AuthInfos[userName] = &clientcmdapi.AuthInfo{
		Exec: &clientcmdapi.ExecConfig{
			APIVersion: "client.authentication.k8s.io/v1beta1",
			Command:    "aws",
			Args: []string{
				"eks", "get-token", "--cluster-name", cluster.Name, "--region", cluster.Region, "--profile", profile, "--output", "json",
			},
		},
	}
	raw.Contexts[contextName] = &clientcmdapi.Context{Cluster: cluster.Name, AuthInfo: userName}
	raw.CurrentContext = contextName
	if err := clientcmd.WriteToFile(*raw, path); err != nil {
		_ = os.RemoveAll(dir)
		return nil, nil, fmt.Errorf("escribiendo kubeconfig temporal: %w", err)
	}
	if err := os.Chmod(path, 0600); err != nil {
		_ = os.RemoveAll(dir)
		return nil, nil, fmt.Errorf("protegiendo kubeconfig temporal: %w", err)
	}

	loadingRules := &clientcmd.ClientConfigLoadingRules{ExplicitPath: path}
	restConfig, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, &clientcmd.ConfigOverrides{}).ClientConfig()
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, nil, fmt.Errorf("creando config del cluster EKS: %w", err)
	}
	cs, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, nil, fmt.Errorf("creando cliente Kubernetes EKS: %w", err)
	}

	info := ClusterInfo{ID: contextName, Name: cluster.Name, Region: cluster.Region, EKS: true}
	client := &Client{
		cs: cs, restConfig: restConfig, clusters: []ClusterInfo{info},
		Kubeconfig: path, Cluster: contextName, ClusterInfo: info,
	}
	cleanup := func() error {
		return os.RemoveAll(dir)
	}
	return client, cleanup, nil
}

func mustDecodeBase64(data string) []byte {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(data))
	if err != nil {
		return []byte(data)
	}
	return decoded
}
