package manager

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/certificate"
)

// storedCertMeta is the on-disk shape of <certName>.json. It is the JSON form
// of lego v4's certificate.Resource and stays fixed, so metadata written by
// older releases loads unchanged and older releases can still read it.
type storedCertMeta struct {
	Domain        string `json:"domain"`
	CertURL       string `json:"certUrl"`
	CertStableURL string `json:"certStableUrl"`
}

// saveCertificates saves the obtained certificate files using the certName.
func saveCertificates(cfg *Config, certName string, resource *certificate.Resource) error {
	certsDir := filepath.Join(cfg.CertStoragePath, "certificates") // Use renamed field
	if err := os.MkdirAll(certsDir, DirPermissions); err != nil {
		return fmt.Errorf("creating certificates directory %s: %w", certsDir, err)
	}

	// Use the provided certName for filenames
	certFile := filepath.Join(certsDir, certName+".crt")
	keyFile := filepath.Join(certsDir, certName+".key")
	issuerFile := filepath.Join(certsDir, certName+".issuer.crt")
	jsonFile := filepath.Join(certsDir, certName+".json")

	// The metadata names the main domain; lego v5 calls it the resource ID.
	mainDomain := resource.ID
	if mainDomain == "" && len(resource.Domains) > 0 {
		mainDomain = resource.Domains[0]
	}
	if mainDomain == "" {
		DefaultLogger.Warnf("Warning: certificate has no main domain, using certName '%s' for metadata.", certName)
		mainDomain = certName
	}

	err := os.WriteFile(certFile, resource.Certificate, CertificatePermissions)
	if err != nil {
		return fmt.Errorf("writing certificate file %s: %w", certFile, err)
	}
	DefaultLogger.Infof("Saved certificate to %s", certFile)

	err = os.WriteFile(keyFile, resource.PrivateKey, PrivateKeyPermissions)
	if err != nil {
		return fmt.Errorf("writing private key file %s: %w", keyFile, err)
	}
	DefaultLogger.Infof("Saved private key to %s", keyFile)

	// Save issuer certificate if present
	if len(resource.IssuerCertificate) > 0 {
		err = os.WriteFile(issuerFile, resource.IssuerCertificate, CertificatePermissions)
		if err != nil {
			// Non-fatal, just log
			DefaultLogger.Warnf("Warning: writing issuer certificate file %s: %v", issuerFile, err)
		} else {
			DefaultLogger.Infof("Saved issuer certificate to %s", issuerFile)
		}
	}

	// Save metadata
	meta := storedCertMeta{Domain: mainDomain, CertURL: resource.CertURL, CertStableURL: resource.CertStableURL}
	jsonBytes, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		// Use certName in the error message
		return fmt.Errorf("marshalling certificate metadata for %s: %w", certName, err)
	}
	err = os.WriteFile(jsonFile, jsonBytes, PrivateKeyPermissions)
	if err != nil {
		return fmt.Errorf("writing certificate metadata file %s: %w", jsonFile, err)
	}
	DefaultLogger.Infof("Saved certificate metadata to %s", jsonFile)

	return nil
}

// LoadCertificateResource loads the certificate metadata from the JSON file.
// Exported function. Accepts certName instead of domain.
func LoadCertificateResource(cfg *Config, certName string) (*certificate.Resource, error) {
	jsonFile := filepath.Join(cfg.CertStoragePath, "certificates", fmt.Sprintf("%s.json", certName)) // Use renamed field

	if _, err := os.Stat(jsonFile); os.IsNotExist(err) {
		// It's okay if the file doesn't exist (e.g., for 'init' action), return specific error?
		// Or let the caller handle os.IsNotExist. Let's return the error.
		return nil, err // Return the os.IsNotExist error
	} else if err != nil {
		// Other stat error
		return nil, fmt.Errorf("checking certificate metadata file %s: %w", jsonFile, err)
	}

	data, err := os.ReadFile(jsonFile)
	if err != nil {
		return nil, fmt.Errorf("reading certificate metadata file %s: %w", jsonFile, err)
	}

	var meta storedCertMeta
	err = json.Unmarshal(data, &meta)
	if err != nil {
		return nil, fmt.Errorf("parsing certificate metadata file %s: %w", jsonFile, err)
	}
	resource := certificate.Resource{
		ID:            meta.Domain,
		CertURL:       meta.CertURL,
		CertStableURL: meta.CertStableURL,
	}

	// We also need to load the private key associated with the certificate
	keyFile := filepath.Join(cfg.CertStoragePath, "certificates", fmt.Sprintf("%s.key", certName)) // Use renamed field
	keyBytes, err := os.ReadFile(keyFile)
	if err != nil {
		// If the key is missing, that's a problem for renewal
		return nil, fmt.Errorf("reading certificate private key file %s: %w", keyFile, err)
	}
	resource.PrivateKey = keyBytes // Lego expects the raw bytes here for renewal

	// Load the actual certificate file content too
	certFile := filepath.Join(cfg.CertStoragePath, "certificates", fmt.Sprintf("%s.crt", certName)) // Use renamed field
	certBytes, err := os.ReadFile(certFile)
	if err != nil {
		// If the cert file is missing, also a problem
		return nil, fmt.Errorf("reading certificate file %s: %w", certFile, err)
	}
	resource.Certificate = certBytes

	// The domain list comes from the certificate itself.
	if certs, parseErr := certcrypto.ParsePEMBundle(certBytes); parseErr == nil && len(certs) > 0 {
		resource.Domains = certcrypto.ExtractDomains(certs[0])
	}

	return &resource, nil
}
