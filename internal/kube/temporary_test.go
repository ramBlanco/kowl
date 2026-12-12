package kube

import (
	"encoding/base64"
	"os"
	"testing"

	"k8s.io/client-go/tools/clientcmd"
	"kowl/internal/aws"
)

func TestBuildTemporaryKubeconfigIsPrivateAndUsesProfile(t *testing.T) {
	client, cleanup, err := NewEKSClient(testEKSCluster(), "engineering")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	path := client.Kubeconfig

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("config permissions = %o, want 600", info.Mode().Perm())
	}
	raw, err := clientcmd.LoadFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	user := raw.AuthInfos[raw.Contexts[raw.CurrentContext].AuthInfo]
	if user.Exec == nil || user.Exec.Command != "aws" {
		t.Fatalf("exec auth not configured: %+v", user.Exec)
	}
	if len(user.Exec.Args) == 0 || user.Exec.Args[0] != "eks" {
		t.Fatalf("unexpected exec args: %v", user.Exec.Args)
	}
	foundProfileArg := false
	for i := 0; i+1 < len(user.Exec.Args); i++ {
		if user.Exec.Args[i] == "--profile" && user.Exec.Args[i+1] == "engineering" {
			foundProfileArg = true
		}
	}
	if !foundProfileArg {
		t.Fatalf("exec auth must specify the selected profile explicitly: %v", user.Exec.Args)
	}
}

func TestBuildTemporaryKubeconfigCleanupRemovesFile(t *testing.T) {
	client, cleanup, err := NewEKSClient(testEKSCluster(), "engineering")
	if err != nil {
		t.Fatal(err)
	}
	path := client.Kubeconfig
	if err := cleanup(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected temporary kubeconfig to be removed, got err=%v", err)
	}
}

func testEKSCluster() aws.EKSCluster {
	cert, err := os.ReadFile("/etc/ssl/certs/ca-certificates.crt")
	if err != nil {
		panic(err)
	}
	return aws.EKSCluster{
		Name: "dev", Region: "us-west-2", Endpoint: "https://example.eks.amazonaws.com",
		CertificateAuthority: base64.StdEncoding.EncodeToString(cert),
	}
}
