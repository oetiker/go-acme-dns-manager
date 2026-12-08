package manager

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Create a temporary directory for the test
	tempDir, err := os.MkdirTemp("", "acmedns-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("Warning: Failed to remove temporary directory: %v", err)
		}
	}()

	// Create a valid config file
	configPath := filepath.Join(tempDir, "config.yaml")
	configContent := []byte(`
email: "test@example.com"
acme_server: "https://acme-staging-v02.api.letsencrypt.org/directory"
acme_dns_server: "https://acme-dns.example.com"
cert_storage_path: ".lego"
auto_domains:
  grace_days: 30
  certs:
    test-cert:
      key_type: "ec256"
      domains:
        - example.com
        - www.example.com
`)
	err = os.WriteFile(configPath, configContent, PrivateKeyPermissions)
	if err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Test loading the config
	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	// Check values
	if cfg.Email != "test@example.com" {
		t.Errorf("Expected Email to be 'test@example.com', got '%s'", cfg.Email)
	}
	if cfg.AcmeServer != "https://acme-staging-v02.api.letsencrypt.org/directory" {
		t.Errorf("Expected AcmeServer to be 'https://acme-staging-v02.api.letsencrypt.org/directory', got '%s'", cfg.AcmeServer)
	}

	// Test auto_domains parsing
	if cfg.AutoDomains == nil {
		t.Fatal("Expected AutoDomains to be non-nil")
	}
	if cfg.AutoDomains.GraceDays != 30 {
		t.Errorf("Expected AutoDomains.GraceDays to be 30, got %d", cfg.AutoDomains.GraceDays)
	}

	// Test certificate-specific key type
	cert, exists := cfg.AutoDomains.Certs["test-cert"]
	if !exists {
		t.Fatal("Expected to find test-cert in auto_domains.certs")
	}
	if cert.KeyType != "ec256" {
		t.Errorf("Expected test-cert key_type to be 'ec256', got '%s'", cert.KeyType)
	}
	if len(cfg.AutoDomains.Certs) != 1 {
		t.Fatalf("Expected 1 cert in AutoDomains.Certs, got %d", len(cfg.AutoDomains.Certs))
	}

	// Test cert domains
	cert, ok := cfg.AutoDomains.Certs["test-cert"]
	if !ok {
		t.Fatal("Expected to find 'test-cert' in AutoDomains.Certs")
	}
	if len(cert.Domains) != 2 {
		t.Fatalf("Expected 2 domains in test-cert, got %d", len(cert.Domains))
	}
	if cert.Domains[0] != "example.com" || cert.Domains[1] != "www.example.com" {
		t.Errorf("Unexpected domains in test-cert: %v", cert.Domains)
	}
}

func TestLoadConfigDomainNormalization(t *testing.T) {
	tests := []struct {
		name        string
		domainsYAML string
		wantDomains []string
		wantErr     bool
		errContains string
	}{
		{
			name:        "unquoted domains",
			domainsYAML: "        - example.com\n        - www.example.com",
			wantDomains: []string{"example.com", "www.example.com"},
		},
		{
			name:        "quoted domains identical to unquoted",
			domainsYAML: `        - "example.com"` + "\n" + `        - "www.example.com"`,
			wantDomains: []string{"example.com", "www.example.com"},
		},
		{
			name:        "domains with leading/trailing whitespace get trimmed",
			domainsYAML: `        - " example.com "` + "\n" + `        - "www.example.com "`,
			wantDomains: []string{"example.com", "www.example.com"},
		},
		{
			name:        "empty domain after trim rejected",
			domainsYAML: `        - " "`,
			wantErr:     true,
			errContains: "empty domain",
		},
		{
			name:        "invalid domain rejected",
			domainsYAML: `        - "not a valid domain!"`,
			wantErr:     true,
			errContains: "does not conform to DNS name standards",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir, err := os.MkdirTemp("", "acmedns-test")
			if err != nil {
				t.Fatalf("Failed to create temp dir: %v", err)
			}
			defer func() {
				if err := os.RemoveAll(tempDir); err != nil {
					t.Logf("Warning: Failed to remove temporary directory: %v", err)
				}
			}()

			configContent := []byte(`
email: "test@example.com"
acme_server: "https://acme-staging-v02.api.letsencrypt.org/directory"
acme_dns_server: "https://acme-dns.example.com"
auto_domains:
  grace_days: 30
  certs:
    test-cert:
      domains:
` + tt.domainsYAML + "\n")

			configPath := filepath.Join(tempDir, "config.yaml")
			if err := os.WriteFile(configPath, configContent, PrivateKeyPermissions); err != nil {
				t.Fatalf("Failed to write test config: %v", err)
			}

			cfg, err := LoadConfig(configPath)
			if tt.wantErr {
				if err == nil {
					t.Fatal("Expected error but got nil")
				}
				if tt.errContains != "" && !bytes.Contains([]byte(err.Error()), []byte(tt.errContains)) {
					t.Errorf("Expected error containing %q, got %q", tt.errContains, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("LoadConfig failed: %v", err)
			}

			cert, ok := cfg.AutoDomains.Certs["test-cert"]
			if !ok {
				t.Fatal("Expected to find test-cert")
			}
			if len(cert.Domains) != len(tt.wantDomains) {
				t.Fatalf("Expected %d domains, got %d: %v", len(tt.wantDomains), len(cert.Domains), cert.Domains)
			}
			for i, want := range tt.wantDomains {
				if cert.Domains[i] != want {
					t.Errorf("Domain[%d]: want %q, got %q", i, want, cert.Domains[i])
				}
			}
		})
	}
}

func TestGenerateDefaultConfig(t *testing.T) {
	var buf bytes.Buffer
	err := GenerateDefaultConfig(&buf)
	if err != nil {
		t.Fatalf("GenerateDefaultConfig failed: %v", err)
	}

	content := buf.String()
	if len(content) == 0 {
		t.Fatal("Expected non-empty default config")
	}

	// Check for expected strings in the config
	expectedStrings := []string{
		"email:", "acme_server:", "key_type:", "acme_dns_server:",
		"cert_storage_path:", "auto_domains:", "grace_days:",
	}

	for _, s := range expectedStrings {
		if !bytes.Contains(buf.Bytes(), []byte(s)) {
			t.Errorf("Expected default config to contain '%s'", s)
		}
	}
}

func TestAccountStoreOperations(t *testing.T) {
	// Create a temporary directory for the test
	tempDir, err := os.MkdirTemp("", "acmedns-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("Warning: Failed to remove temporary directory: %v", err)
		}
	}()

	// Create a store with a temporary file path
	storePath := filepath.Join(tempDir, "accounts.json")
	store, err := NewAccountStore(storePath)
	if err != nil {
		t.Fatalf("NewAccountStore failed: %v", err)
	}

	// Test setting and getting an account
	testAccount := AcmeDnsAccount{
		Username:   "testuser",
		Password:   "testpass",
		FullDomain: "test.acme-dns.example.com",
		SubDomain:  "test",
	}

	store.SetAccount("example.com", testAccount)

	// Test retrieval
	retrieved, exists := store.GetAccount("example.com")
	if !exists {
		t.Fatal("Expected account to exist")
	}

	if retrieved.Username != testAccount.Username ||
		retrieved.Password != testAccount.Password ||
		retrieved.FullDomain != testAccount.FullDomain ||
		retrieved.SubDomain != testAccount.SubDomain {
		t.Errorf("Retrieved account doesn't match what was set")
	}

	// Test saving
	err = store.SaveAccounts()
	if err != nil {
		t.Fatalf("SaveAccounts failed: %v", err)
	}

	// Test loading from file
	newStore, err := NewAccountStore(storePath)
	if err != nil {
		t.Fatalf("NewAccountStore (reload) failed: %v", err)
	}

	// Check if account was loaded correctly
	reloaded, exists := newStore.GetAccount("example.com")
	if !exists {
		t.Fatal("Expected account to exist after reload")
	}

	if reloaded.Username != testAccount.Username {
		t.Errorf("Reloaded account username doesn't match: got %s, want %s",
			reloaded.Username, testAccount.Username)
	}
}
