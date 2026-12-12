package tui

import (
	"testing"

	"kowl/internal/aws"
	"kowl/internal/kube"
)

func TestAWSProfileIsStoredWhilePreparingEKSSelection(t *testing.T) {
	m := New(nil, "")
	updated, cmd := m.Update(awsProfileValidatedMsg{profile: "engineering"})
	m = updated.(Model)

	if cmd == nil {
		t.Fatal("validating an AWS profile should schedule EKS discovery")
	}
	if m.awsProfile != "engineering" {
		t.Fatalf("awsProfile = %q, want engineering", m.awsProfile)
	}
	if m.loadLabel != "Consultando clusters EKS…" {
		t.Fatalf("load label = %q, want EKS discovery label", m.loadLabel)
	}
}

func TestSelectingEKSClusterKeepsProfileForTemporaryClient(t *testing.T) {
	m := New(nil, "")
	m.awsProfile = "engineering"
	m.eksClusters = []aws.EKSCluster{{Name: "dev", Region: "us-east-1"}}

	updated, cmd := m.Update(eksClusterSelectedMsg{
		client:  &kube.Client{ClusterInfo: kube.ClusterInfo{Name: "dev", EKS: true}},
		cleanup: func() error { return nil },
		profile: "engineering",
	})
	m = updated.(Model)

	if cmd == nil {
		t.Fatal("selecting an EKS cluster should schedule pod loading")
	}
	if m.awsProfile != "engineering" {
		t.Fatalf("awsProfile = %q, want engineering", m.awsProfile)
	}
}

func TestSwitchingBackToKubeconfigClearsAWSProfile(t *testing.T) {
	m := New(nil, "")
	m.awsProfile = "engineering"

	updated, _ := m.Update(clusterSwitchedMsg{client: nil})
	m = updated.(Model)

	if m.awsProfile != "" {
		t.Fatalf("awsProfile = %q, want empty after kubeconfig switch", m.awsProfile)
	}
	if m.view != viewPods {
		t.Fatalf("view = %v, want pods", m.view)
	}
}
