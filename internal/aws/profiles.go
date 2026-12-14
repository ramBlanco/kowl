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
	Name             string
	Region           string
	SSOSession       string
	SSOAutoPopulated bool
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

	profiles := map[string]Profile{"default": {Name: "default"}}
	if err := parseConfigFile(configPath, profiles); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("leyendo perfiles AWS: %w", err)
	}
	if err := parseCredentialsFile(credentialsPath, profiles); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("leyendo perfiles AWS: %w", err)
	}

	out := make([]Profile, 0, len(profiles))
	for _, profile := range profiles {
		out = append(out, profile)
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

// parseConfigFile reads profile metadata and the shared SSO session reference.
// AWS stores reusable SSO sessions in sections such as:
//
//	[sso-session organization]
//	[profile account-admin]
//	sso_session = organization
//
// The session itself is not an AWS profile and must not be shown in the picker.
func parseConfigFile(path string, profiles map[string]Profile) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	currentProfile := ""
	currentSession := ""
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section := strings.TrimSpace(line[1 : len(line)-1])
			currentProfile, currentSession = "", ""
			switch {
			case section == "default":
				currentProfile = "default"
			case strings.HasPrefix(section, "profile "):
				currentProfile = strings.TrimSpace(strings.TrimPrefix(section, "profile "))
			case strings.HasPrefix(section, "sso-session "):
				currentSession = strings.TrimSpace(strings.TrimPrefix(section, "sso-session "))
			}
			if currentProfile != "" {
				if profile, ok := profiles[currentProfile]; ok {
					profiles[currentProfile] = profile
				} else {
					profiles[currentProfile] = Profile{Name: currentProfile}
				}
			}
			continue
		}

		key, value, ok := configKeyValue(line)
		if !ok {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		switch {
		case currentProfile != "":
			profile := profiles[currentProfile]
			switch key {
			case "region":
				profile.Region = value
			case "sso_session":
				profile.SSOSession = value
			case "sso_auto_populated":
				profile.SSOAutoPopulated = strings.EqualFold(value, "true")
			}
			profiles[currentProfile] = profile
		case currentSession != "":
			// Session settings are consumed by AWS CLI. Kowl only needs
			// the session name referenced by the profile.
		}
	}
	return scanner.Err()
}

func parseCredentialsFile(path string, profiles map[string]Profile) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	current := ""
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			current = strings.TrimSpace(line[1 : len(line)-1])
			if current != "" {
				if _, ok := profiles[current]; !ok {
					profiles[current] = Profile{Name: current}
				}
			}
		}
	}
	return scanner.Err()
}

func configKeyValue(line string) (string, string, bool) {
	key, value, ok := strings.Cut(line, "=")
	if !ok {
		key, value, ok = strings.Cut(line, " ")
	}
	return strings.TrimSpace(key), value, ok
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
//
// Profiles generated with the modern AWS SSO configuration share credentials
// through an [sso-session ...] section. Logging in with --sso-session makes
// the resulting session available to every profile that references it, so
// switching profiles does not require another device authorization.
func Login(profile string) (*exec.Cmd, error) {
	if strings.TrimSpace(profile) == "" {
		return nil, fmt.Errorf("el perfil AWS no puede estar vacío")
	}
	profiles, err := listConfiguredProfiles()
	if err != nil {
		return nil, err
	}
	if configured, ok := profiles[profile]; ok && configured.SSOSession != "" {
		return exec.Command("aws", "sso", "login", "--sso-session", configured.SSOSession), nil
	}
	return exec.Command("aws", "sso", "login", "--profile", profile), nil
}

func listConfiguredProfiles() (map[string]Profile, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolviendo home del usuario: %w", err)
	}
	configPath := os.Getenv("AWS_CONFIG_FILE")
	if configPath == "" {
		configPath = filepath.Join(home, ".aws", "config")
	}
	profiles := map[string]Profile{}
	if err := parseConfigFile(configPath, profiles); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("leyendo perfiles AWS: %w", err)
	}
	return profiles, nil
}
