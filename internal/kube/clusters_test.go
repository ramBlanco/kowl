package kube

import (
	"testing"

	"k8s.io/client-go/tools/clientcmd/api"
)

func TestClusterInfosMarksK3DAndPrioritizesEKS(t *testing.T) {
	raw := api.Config{
		Clusters: map[string]*api.Cluster{
			"local": {Server: "https://127.0.0.1:6445"},
			"eks":   {Server: "https://abc.us-west-2.eks.amazonaws.com"},
			"other": {Server: "https://10.0.0.2:6443"},
		},
		Contexts: map[string]*api.Context{
			"k3d-dev": {Cluster: "local"},
			"prod":    {Cluster: "eks"},
			"staging": {Cluster: "other"},
		},
	}

	got := clusterInfos(raw)
	if len(got) != 3 {
		t.Fatalf("se esperaban 3 clusters, llegaron %d", len(got))
	}
	if !got[0].EKS || got[0].ID != "prod" {
		t.Fatalf("EKS debe quedar primero, got %+v", got[0])
	}
	if !got[1].K3D || got[1].ID != "k3d-dev" {
		t.Fatalf("el contexto k3d debe detectarse, got %+v", got[1])
	}
	if got[2].EKS || got[2].K3D {
		t.Fatalf("un cluster genérico no debe etiquetarse como EKS/k3d: %+v", got[2])
	}
}
