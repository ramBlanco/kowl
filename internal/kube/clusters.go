package kube

import (
	"sort"
	"strings"

	"k8s.io/client-go/tools/clientcmd/api"
)

type ClusterInfo struct {
	ID     string
	Name   string
	Region string
	EKS    bool
	K3D    bool
}

func (c *Client) Clusters() []ClusterInfo {
	return c.clusters
}

func clusterInfos(raw api.Config) []ClusterInfo {
	infos := make([]ClusterInfo, 0, len(raw.Contexts))

	for id, kctx := range raw.Contexts {
		info := ClusterInfo{ID: id, Name: kctx.Cluster}

		var server string
		if cl := raw.Clusters[kctx.Cluster]; cl != nil {
			server = cl.Server
		}

		var args []string
		if au := raw.AuthInfos[kctx.AuthInfo]; au != nil && au.Exec != nil {
			args = au.Exec.Args
		}

		switch {
		case strings.HasPrefix(kctx.Cluster, "arn:aws:eks"):
			parts := strings.Split(kctx.Cluster, ":")
			info.EKS = true
			if len(parts) >= 6 {
				info.Region = parts[3]
				info.Name = strings.TrimPrefix(parts[5], "cluster/")
			}
		case strings.Contains(server, ".eks.amazonaws.com"):
			info.EKS = true
			info.Region = regionFromHost(server)
			if name := argValue(args, "--cluster-name"); name != "" {
				info.Name = name
			}
		case strings.Contains(strings.ToLower(id), "k3d-") || strings.Contains(strings.ToLower(kctx.Cluster), "k3d-") || strings.Contains(server, "127.0.0.1:") || strings.Contains(server, "localhost:"):
			info.K3D = true
			info.Name = strings.TrimPrefix(id, "k3d-")
			if info.Name == id {
				info.Name = strings.TrimPrefix(kctx.Cluster, "k3d-")
			}
		}

		if info.EKS && info.Region == "" {
			info.Region = argValue(args, "--region")
		}

		infos = append(infos, info)
	}

	sort.Slice(infos, func(i, j int) bool {
		if infos[i].EKS != infos[j].EKS {
			return infos[i].EKS
		}
		if infos[i].K3D != infos[j].K3D {
			return infos[i].K3D
		}
		return infos[i].ID < infos[j].ID
	})

	return infos
}

func regionFromHost(server string) string {
	host := strings.TrimPrefix(strings.TrimPrefix(server, "https://"), "http://")
	host, _, _ = strings.Cut(host, "/")
	parts := strings.Split(host, ".")
	for i, p := range parts {
		if p == "eks" && i > 0 {
			return parts[i-1]
		}
	}
	return ""
}

func argValue(args []string, flag string) string {
	for i, a := range args {
		if v, ok := strings.CutPrefix(a, flag+"="); ok {
			return v
		}
		if a == flag && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}
