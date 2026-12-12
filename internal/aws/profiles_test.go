package aws

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestListProfilesReadsNamesAndRegionsWithoutCredentials(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")
	credentialsPath := filepath.Join(dir, "credentials")
	if err := os.WriteFile(configPath, []byte("[default]\nregion = us-east-1\n[profile dev]\nregion = us-west-2\nsso_start_url = https://example.awsapps.com/start\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(credentialsPath, []byte("[prod]\naws_access_key_id = SHOULD_NOT_BE_READ\naws_secret_access_key = SECRET\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AWS_CONFIG_FILE", configPath)
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", credentialsPath)

	got, err := ListProfiles()
	if err != nil {
		t.Fatal(err)
	}
	want := []Profile{{Name: "default", Region: "us-east-1"}, {Name: "dev", Region: "us-west-2"}, {Name: "prod"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("profiles = %#v, want %#v", got, want)
	}
}

func TestParseProfileFileIgnoresCredentialValuesAndComments(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	content := "# [profile fake]\n[profile real]\nregion = eu-west-1\n; region = ap-southeast-1\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	if err := parseProfileFile(path, true, got); err != nil {
		t.Fatal(err)
	}
	if got["fake"] != "" {
		t.Fatalf("comment created fake profile: %#v", got)
	}
	if got["real"] != "eu-west-1" {
		t.Fatalf("region = %q, want eu-west-1", got["real"])
	}
}
