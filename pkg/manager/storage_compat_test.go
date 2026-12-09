package manager

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Account files written by releases built on lego v4 hold registration.Resource
// as {"body": ..., "uri": ...}. They must load unchanged, and saving must keep
// that shape so older releases can still read the file.
func TestAccountFileKeepsV4Format(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &Config{
		CertStoragePath: tmpDir,
		AcmeServer:      "https://acme-staging-v02.api.letsencrypt.org/directory",
		Email:           "test@example.com",
	}

	serverDir := filepath.Join(tmpDir, "accounts", "acme-staging-v02.api.letsencrypt.org")
	if err := os.MkdirAll(serverDir, 0o700); err != nil {
		t.Fatal(err)
	}
	oldAccount := `{
  "body": {
    "status": "valid",
    "contact": ["mailto:test@example.com"]
  },
  "uri": "https://acme-staging-v02.api.letsencrypt.org/acme/acct/123456"
}`
	accountFile := filepath.Join(serverDir, "account.json")
	if err := os.WriteFile(accountFile, []byte(oldAccount), 0o600); err != nil {
		t.Fatal(err)
	}

	user, err := createOrLoadUser(cfg)
	if err != nil {
		t.Fatalf("createOrLoadUser: %v", err)
	}
	if user.Registration == nil {
		t.Fatal("registration from the v4 account file was not loaded")
	}
	if got, want := user.Registration.Location, "https://acme-staging-v02.api.letsencrypt.org/acme/acct/123456"; got != want {
		t.Errorf("account URL: got %q, want %q", got, want)
	}
	if got := user.Registration.Status; got != "valid" {
		t.Errorf("account status: got %q, want %q", got, "valid")
	}
	if user.GetPrivateKey() == nil {
		t.Error("account key was not created")
	}

	if err := saveUser(cfg, user); err != nil {
		t.Fatalf("saveUser: %v", err)
	}
	raw, err := os.ReadFile(accountFile)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]json.RawMessage
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if _, ok := saved["body"]; !ok {
		t.Errorf("saved account file lost the \"body\" key: %s", raw)
	}
	var uri string
	if err := json.Unmarshal(saved["uri"], &uri); err != nil || uri != "https://acme-staging-v02.api.letsencrypt.org/acme/acct/123456" {
		t.Errorf("saved account file has wrong \"uri\": %s", raw)
	}
	if _, ok := saved["accountURL"]; ok {
		t.Errorf("saved account file uses the lego v5 shape: %s", raw)
	}
}

// Certificate metadata written by releases built on lego v4 holds
// {"domain", "certUrl", "certStableUrl"}. It must load unchanged.
func TestCertificateMetadataKeepsV4Format(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &Config{CertStoragePath: tmpDir}
	certsDir := filepath.Join(tmpDir, "certificates")
	if err := os.MkdirAll(certsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	oldMeta := `{
  "domain": "example.com",
  "certUrl": "https://acme.example/cert/1",
  "certStableUrl": "https://acme.example/cert/1-stable"
}`
	files := map[string]string{
		"old.json": oldMeta,
		"old.crt":  "-----BEGIN CERTIFICATE-----\nFAKE\n-----END CERTIFICATE-----\n",
		"old.key":  "-----BEGIN PRIVATE KEY-----\nFAKE\n-----END PRIVATE KEY-----\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(certsDir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	res, err := LoadCertificateResource(cfg, "old")
	if err != nil {
		t.Fatalf("LoadCertificateResource: %v", err)
	}
	if res.ID != "example.com" {
		t.Errorf("main domain: got %q, want %q", res.ID, "example.com")
	}
	if res.CertURL != "https://acme.example/cert/1" || res.CertStableURL != "https://acme.example/cert/1-stable" {
		t.Errorf("certificate URLs not loaded: %+v", res)
	}
	if len(res.PrivateKey) == 0 || len(res.Certificate) == 0 {
		t.Error("certificate or key bytes not loaded")
	}
}
