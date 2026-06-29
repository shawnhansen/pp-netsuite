package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AccountID      string
	ConsumerKey    string
	ConsumerSecret string
	TokenID        string
	TokenSecret    string
	RESTBaseURL    string
	WebBaseURL     string
	Timeout        time.Duration
	LoadedEnvFiles []string
}

type Options struct {
	EnvFiles []string
}

func Load(opts Options) (Config, error) {
	loaded, err := loadEnvFiles(opts.EnvFiles)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		AccountID:      firstEnv("NETSUITE_ACCOUNT_ID", "ACCOUNT_ID"),
		ConsumerKey:    firstEnv("NETSUITE_CONSUMER_KEY", "CONSUMER_KEY"),
		ConsumerSecret: firstEnv("NETSUITE_CONSUMER_SECRET", "CONSUMER_SECRET"),
		TokenID:        firstEnv("NETSUITE_TOKEN_ID", "TOKEN_ID"),
		TokenSecret:    firstEnv("NETSUITE_TOKEN_SECRET", "TOKEN_SECRET"),
		RESTBaseURL:    firstEnv("NETSUITE_REST_BASE_URL", "REST_SERVICES", "COMPANY_URL"),
		WebBaseURL:     firstEnv("NETSUITE_WEB_BASE_URL"),
		Timeout:        parseSeconds(firstEnv("NETSUITE_TIMEOUT_SECONDS")),
		LoadedEnvFiles: loaded,
	}

	if cfg.WebBaseURL == "" {
		cfg.WebBaseURL = "https://system.netsuite.com"
	}
	if cfg.RESTBaseURL == "" && cfg.AccountID != "" {
		cfg.RESTBaseURL = DeriveRESTBaseURL(cfg.AccountID)
	}
	cfg.RESTBaseURL = NormalizeRESTBaseURL(cfg.RESTBaseURL)

	return cfg, nil
}

func (c Config) MissingRequired() []string {
	checks := []struct {
		name  string
		value string
	}{
		{"NETSUITE_ACCOUNT_ID", c.AccountID},
		{"NETSUITE_CONSUMER_KEY", c.ConsumerKey},
		{"NETSUITE_CONSUMER_SECRET", c.ConsumerSecret},
		{"NETSUITE_TOKEN_ID", c.TokenID},
		{"NETSUITE_TOKEN_SECRET", c.TokenSecret},
		{"NETSUITE_REST_BASE_URL", c.RESTBaseURL},
	}

	var missing []string
	for _, check := range checks {
		if strings.TrimSpace(check.value) == "" {
			missing = append(missing, check.name)
		}
	}
	return missing
}

func (c Config) Validate() error {
	if missing := c.MissingRequired(); len(missing) > 0 {
		return fmt.Errorf("missing NetSuite configuration: %s", strings.Join(missing, ", "))
	}
	return nil
}

func DeriveRESTBaseURL(accountID string) string {
	account := strings.ToLower(strings.TrimSpace(accountID))
	account = strings.ReplaceAll(account, "_", "-")
	return fmt.Sprintf("https://%s.suitetalk.api.netsuite.com/services/rest", account)
}

func NormalizeRESTBaseURL(baseURL string) string {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" || strings.HasSuffix(baseURL, "/services/rest") {
		return baseURL
	}
	return baseURL + "/services/rest"
}

func parseSeconds(value string) time.Duration {
	if seconds, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	return 0
}

func firstEnv(names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}

func loadEnvFiles(explicit []string) ([]string, error) {
	files := explicit
	if len(files) == 0 {
		files = []string{".env", ".env.local"}
	}

	var loaded []string
	for _, file := range files {
		if file == "" {
			continue
		}
		path, err := filepath.Abs(file)
		if err != nil {
			return loaded, err
		}
		if _, err := os.Stat(path); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return loaded, err
		}
		if err := loadEnvFile(path); err != nil {
			return loaded, err
		}
		loaded = append(loaded, file)
	}
	return loaded, nil
}

func loadEnvFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		key, value, ok := parseEnvLine(scanner.Text())
		if !ok {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
	return scanner.Err()
}

func parseEnvLine(line string) (string, string, bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	line = strings.TrimPrefix(line, "export ")
	idx := strings.Index(line, "=")
	if idx <= 0 {
		return "", "", false
	}
	key := strings.TrimSpace(line[:idx])
	value := strings.TrimSpace(line[idx+1:])
	if key == "" || strings.HasPrefix(key, "#") {
		return "", "", false
	}
	if len(value) >= 2 {
		quote := value[0]
		if (quote == '"' || quote == '\'') && value[len(value)-1] == quote {
			value = value[1 : len(value)-1]
		}
	}
	return key, value, true
}
