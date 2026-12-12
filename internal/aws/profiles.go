package aws

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Profile contains only non-secret AWS profile metadata.
type Profile struct {
	Name   string
	Region string
}

// ListProfiles reads profile names from the AWS shared config and credentials
// files. It intentionally does not parse or return credential values.
func ListProfiles() ([]Profile, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolviendo home del usuario: %w", err)
	}

	configPath := os.Getenv("AWS_CONFIG_FILE")
	if configPath == "" {
		configPath = filepath.Join(home, ".aws", "config")
	}
	credentialsPath := os.Getenv("AWS_SHARED_CREDENTIALS_FILE")
	if credentialsPath == "" {
		credentialsPath = filepath.Join(home, ".aws", "credentials")
	}

	profiles := map[string]string{"default": ""}
	if err := parseProfileFile(configPath, true, profiles); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("leyendo perfiles AWS: %w", err)
	}
	if err := parseProfileFile(credentialsPath, false, profiles); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("leyendo perfiles AWS: %w", err)
	}

	out := make([]Profile, 0, len(profiles))
	for name, region := range profiles {
		out = append(out, Profile{Name: name, Region: region})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == out[j].Name {
			return false
		}
		if out[i].Name == "default" {
			return true
		}
		if out[j].Name == "default" {
			return false
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func parseProfileFile(path string, configFile bool, profiles map[string]string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	current := ""
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		rawLine := scanner.Text()
		if strings.HasPrefix(strings.TrimSpace(rawLine), "#") || strings.HasPrefix(strings.TrimSpace(rawLine), ";") {
			continue
		}
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section := strings.TrimSpace(line[1 : len(line)-1])
			if section == "default" {
				current = "default"
			} else if configFile && strings.HasPrefix(section, "profile ") {
				current = strings.TrimSpace(strings.TrimPrefix(section, "profile "))
			} else if !configFile {
				current = section
			} else {
				current = ""
			}
			if current != "" {
				if _, ok := profiles[current]; !ok {
					profiles[current] = ""
				}
			}
			continue
		}
		if current == "" || !configFile {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			key, value, ok = strings.Cut(line, " ")
		}
		if ok && strings.TrimSpace(key) == "region" {
			profiles[current] = strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return scanner.Err()
}

// ValidateProfile checks that the selected profile can obtain AWS credentials.
func ValidateProfile(profile string) error {
	if strings.TrimSpace(profile) == "" {
		return fmt.Errorf("el perfil AWS no puede estar vacío")
	}
	if _, err := exec.LookPath("aws"); err != nil {
		return fmt.Errorf("no se encontró AWS CLI en PATH: %w", err)
	}
	cmd := exec.Command("aws", "sts", "get-caller-identity", "--profile", profile, "--output", "json")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("no se pudo validar el perfil %q: %w", profile, err)
	}
	return nil
}

// Login starts the AWS CLI SSO login flow for the selected profile.
func Login(profile string) *exec.Cmd {
	return exec.Command("aws", "sso", "login", "--profile", profile)
}
