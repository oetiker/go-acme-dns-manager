# go-acme-dns-manager

[![CI](https://github.com/oetiker/go-acme-dns-manager/actions/workflows/ci.yml/badge.svg)](https://github.com/oetiker/go-acme-dns-manager/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/oetiker/go-acme-dns-manager)](https://github.com/oetiker/go-acme-dns-manager/releases/latest)

A command line tool that obtains and renews Let's Encrypt certificates
through the DNS-01 challenge, using an [acme-dns](https://github.com/joohoi/acme-dns)
server. It registers the acme-dns accounts it needs, prints the CNAME records
your DNS zone must carry, and renews the certificates from cron.

The full reference is the manual, [docs/manual.md](docs/manual.md), also
installed as `man go-acme-dns-manager`.

## What it is for

**Wildcard certificates kept in one place.** Run the tool on one central,
well-protected host. It holds the ACME and acme-dns credentials and the
private keys, and you push the certificates from there to the services that
use them. The services never get the ability to issue certificates. The
acme-dns server can further restrict access by IP address.

**Certificates for internal services.** The DNS-01 challenge does not need
the service to be reachable from the internet, so a host such as
`grafana.internal.example.com` on a private network gets a certificate that
browsers trust without a private CA.

The tool does one job. It runs from cron or a systemd timer, not as a daemon,
and it has no web interface, no API and no notifications.

## Install

Debian and Ubuntu:

```sh
sudo install -d -m 0755 /etc/apt/keyrings
sudo curl -fsSL -o /etc/apt/keyrings/gitea-oposs.asc https://gitea.oetiker.ch/api/packages/oposs/debian/repository.key
echo "deb [signed-by=/etc/apt/keyrings/gitea-oposs.asc] https://gitea.oetiker.ch/api/packages/oposs/debian stable main" | sudo tee /etc/apt/sources.list.d/oposs.list
sudo apt update && sudo apt install go-acme-dns-manager
```

Fedora, RHEL, Rocky and Alma:

```sh
sudo curl -fsSL -o /etc/yum.repos.d/oposs.repo https://gitea.oetiker.ch/api/packages/oposs/rpm.repo
sudo dnf install go-acme-dns-manager
```

Homebrew:

```sh
brew tap oetiker/go-acme-dns-manager https://github.com/oetiker/go-acme-dns-manager
brew trust --formula oetiker/go-acme-dns-manager/go-acme-dns-manager
brew install go-acme-dns-manager
```

`brew trust` exists from Homebrew 6 on; skip it on older versions.

mise:

```sh
mise use -g github:oetiker/go-acme-dns-manager
```

Direct download, for Linux, macOS, Windows and illumos:
<https://github.com/oetiker/go-acme-dns-manager/releases/latest>

From source, with Go 1.24 or later:

```sh
git clone https://github.com/oetiker/go-acme-dns-manager.git
cd go-acme-dns-manager
make build
```

The binary lands in `build/go-acme-dns-manager`.

## Configuration

Print a template and edit it:

```sh
go-acme-dns-manager -print-config-template > config.yaml
```

```yaml
# Configuration for go-acme-dns-manager

# Email address for Let's Encrypt registration and notifications
email: "your-email@example.com" # <-- EDIT THIS

# Let's Encrypt ACME server URL
# Production: https://acme-v02.api.letsencrypt.org/directory
# Staging: https://acme-staging-v02.api.letsencrypt.org/directory
acme_server: "https://acme-staging-v02.api.letsencrypt.org/directory" # <-- Use production URL when ready (Renamed from lego_server)

# Key type for the certificate (e.g., rsa2048, rsa4096, ec256, ec384)
key_type: "ec256"

# URL of your acme-dns server (e.g., https://acme-dns.example.com)
acme_dns_server: "https://acme-dns.oetiker.ch" # <-- EDIT THIS if different

# DNS resolver to use for CNAME verification checks (optional, uses system default if empty)
# Example: "1.1.1.1:53" or "8.8.8.8"
dns_resolver: ""

# Path where Let's Encrypt certificates, account info, and acme-dns credentials will be stored.
# Relative paths are relative to the directory containing this config file.
# Default is '.lego' inside the config file directory.
cert_storage_path: ".lego" # <-- Renamed from lego_storage_path

# Timeout for ACME challenges (e.g., DNS propagation checks). Default: 10m
# Format: Go duration string (e.g., "5m", "10m30s", "1h")
challenge_timeout: "10m"

# Timeout for HTTP requests made to the ACME server. Default: 30s
# Format: Go duration string (e.g., "30s", "1m")
http_timeout: "30s"

# Storage for acme-dns account credentials is now in a separate JSON file:
# See '<cert_storage_path>/acme-dns-accounts.json'

# Optional section for configuring automatic renewals via the -auto flag.
# If this section is present and -auto is used, the tool will check
# certificates defined here and renew them if they expire within 'graceDays'.
#auto_domains:
#  grace_days: 30 # Renew certs expiring within this many days (default: 30)
#  certs:
#    # The key here (e.g., 'my-main-site') is the name used for certificate files
#    # stored in '<cert_storage_path>/certificates/my-main-site.crt' etc.
#    my-main-site:
#      key_type: "ec256"       # Optional: Override global key_type for this cert
#      domains:
#        - example.com         # First domain is the Common Name (CN)
#        - www.example.com
#    another-service:
#      domains:
#        - service.example.com```

The program reads `config.yaml` from the current directory unless you name
another file with `-config`. The manual lists every key with its default.

## Usage

Request certificates by naming them on the command line, as
`cert-name@domain,domain,...`, optionally followed by `/key_type=TYPE`:

```sh
go-acme-dns-manager -config my.yaml web@example.com,www.example.com
go-acme-dns-manager -config my.yaml web@a.com,b.com mail.example.com api@c.com/key_type=ec384
```

A bare domain such as `mail.example.com` is a certificate named after the
domain. Wildcards such as `*.example.com` work and share the acme-dns account
of their base domain.

Or list the certificates in the `auto_domains` section of the configuration
and run in automatic mode, which requests missing certificates, renews those
that expire within `grace_days` and reissues those whose domain list changed:

```sh
go-acme-dns-manager -config my.yaml -auto
```

On the first run for a new domain, the tool registers it with the acme-dns
server, prints the records to add and exits:

```
===== REQUIRED DNS CHANGES =====
Add the following CNAME records to your DNS:

; example.com, www.example.com
_acme-challenge.example.com. IN CNAME 1234abcd-wxyz-9876-asdf.acme-dns.yourdomain.com.

; *.example.org (wildcard)
_acme-challenge.example.org. IN CNAME 5678efgh-ijkl-5432-mnop.acme-dns.yourdomain.com.
```

Add the records to your zone and run the same command again. The tool checks
the records, then requests the certificate. Certificates and keys land in
`<cert_storage_path>/certificates/`.

To renew from cron:

```cron
30 3 * * * /usr/bin/go-acme-dns-manager -auto -quiet -config /etc/go-acme-dns-manager/config.yaml
```

`-log-level` and `-log-format` control the log; the manual describes them.

## Development

```sh
make test       # unit tests
make test-all   # with the integration tests
make man        # build man/go-acme-dns-manager.1
```

[ROADMAP.md](ROADMAP.md) describes the structure of the code and the tests.
[docs/adr/](docs/adr/) holds the architecture decisions.

## License

MIT, see [LICENSE](LICENSE).
