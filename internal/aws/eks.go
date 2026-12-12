package aws

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"
)

type EKSCluster struct {
	Name                 string
	ARN                  string
	Region               string
	Status               string
	Endpoint             string
	CertificateAuthority string
}

type listClustersOutput struct {
	Clusters []string `json:"clusters"`
}

type describeClusterOutput struct {
	Cluster struct {
		Name                 string `json:"name"`
		ARN                  string `json:"arn"`
		Status               string `json:"status"`
		Endpoint             string `json:"endpoint"`
		CertificateAuthority struct {
			Data string `json:"data"`
		} `json:"certificateAuthority"`
	} `json:"cluster"`
}

func ListEKSClusters(ctx context.Context, profile, region string) ([]EKSCluster, error) {
	if strings.TrimSpace(profile) == "" {
		return nil, fmt.Errorf("el perfil AWS no puede estar vacío")
	}
	if strings.TrimSpace(region) == "" {
		return nil, fmt.Errorf("el perfil AWS %q no tiene región configurada; configure region en ~/.aws/config", profile)
	}
	if _, err := exec.LookPath("aws"); err != nil {
		return nil, fmt.Errorf("no se encontró AWS CLI en PATH: %w", err)
	}
	args := []string{"eks", "list-clusters", "--profile", profile, "--region", region, "--output", "json"}
	cmd := exec.CommandContext(ctx, "aws", args...)
	cmd.WaitDelay = 2 * time.Second
	output, err := cmd.Output()
	if err != nil {
		return nil, awsCommandError(cmd, err)
	}
	var listed listClustersOutput
	if err := json.Unmarshal(output, &listed); err != nil {
		return nil, fmt.Errorf("interpretando lista de clusters EKS: %w", err)
	}

	clusters := make([]EKSCluster, 0, len(listed.Clusters))
	for _, name := range listed.Clusters {
		describeArgs := []string{"eks", "describe-cluster", "--name", name, "--profile", profile, "--region", region, "--output", "json"}
		describeCmd := exec.CommandContext(ctx, "aws", describeArgs...)
		describeCmd.WaitDelay = 2 * time.Second
		describeOutput, err := describeCmd.Output()
		if err != nil {
			return nil, awsCommandError(describeCmd, err)
		}
		var detail describeClusterOutput
		if err := json.Unmarshal(describeOutput, &detail); err != nil {
			return nil, fmt.Errorf("interpretando descripción de cluster EKS %q: %w", name, err)
		}
		if detail.Cluster.Endpoint == "" || detail.Cluster.CertificateAuthority.Data == "" {
			return nil, fmt.Errorf("el cluster EKS %q no devolvió endpoint o certificado CA", name)
		}
		clusters = append(clusters, EKSCluster{
			Name: name, ARN: detail.Cluster.ARN, Region: region, Status: detail.Cluster.Status,
			Endpoint: detail.Cluster.Endpoint, CertificateAuthority: detail.Cluster.CertificateAuthority.Data,
		})
	}
	sort.Slice(clusters, func(i, j int) bool { return clusters[i].Name < clusters[j].Name })
	return clusters, nil
}

func awsCommandError(_ *exec.Cmd, err error) error {
	return fmt.Errorf("comando AWS falló: %w", err)
}
