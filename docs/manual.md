---
title: GO-ACME-DNS-MANAGER
section: 1
header: go-acme-dns-manager manual
footer: go-acme-dns-manager
date: 2026-12-08
---

# NAME

go-acme-dns-manager - obtain and renew ACME certificates with DNS-01 challenges through acme-dns

# SYNOPSIS

**go-acme-dns-manager** [*options*] *cert-request* ...

**go-acme-dns-manager** [*options*] **-auto**

**go-acme-dns-manager** **-print-config-template**

**go-acme-dns-manager** **-version**

# DESCRIPTION

**go-acme-dns-manager** obtains certificates from an ACME server such as Let's Encrypt and renews them.
It answers the DNS-01 challenge through an acme-dns server, so the hosts named in a certificate need not be reachable from the internet.

For every domain without acme-dns credentials, the program registers an account on the acme-dns server and stores the credentials in *acme-dns-accounts.json*.
It then prints the `_acme-challenge` CNAME records the DNS zone needs, in BIND zone file format, and exits.
Once the records are in place, the next run checks them, requests the certificate and writes it to the storage directory.
A wildcard domain and its base domain share one acme-dns account and one CNAME record on the base domain.

The program runs in one of two modes.

Manual mode
:   Each *cert-request* argument names one certificate:

    *cert-name*`@`*domain*[`,`*domain*...][`/key_type=`*type*]

    The first domain becomes the common name.
    A request that is a single domain without *cert-name* uses the domain as the certificate name.
    When the certificate exists, the program renews it.
    When the requested domains differ from those in the existing certificate, it requests a new certificate.

Automatic mode
:   With **-auto**, the program reads the certificates from the `auto_domains` section of the configuration file and takes no *cert-request* arguments.
    It requests each certificate that does not exist yet, renews each one that expires within `grace_days`, and requests a new one when the configured domains differ from those in the certificate.
    The mode suits a daily cron job or systemd timer.

Before it prints DNS instructions, the program collects the missing records of all certificates of the run, so one run lists every record to add.

# CONFIGURATION

The configuration file is YAML.
**-print-config-template** prints a commented template.
The program checks the file against a schema and stops at an unknown key or a value of the wrong type.

- `email`: Contact address for the ACME account. Required.
- `acme_server`: Directory URL of the ACME server, for example `https://acme-v02.api.letsencrypt.org/directory` or the staging URL `https://acme-staging-v02.api.letsencrypt.org/directory`. Required.
- `acme_dns_server`: Base URL of the acme-dns server. Required.
- `key_type`: Key type of the certificates: `rsa2048`, `rsa3072`, `rsa4096`, `ec256` or `ec384`. Default `rsa4096`.
- `dns_resolver`: DNS server for the CNAME checks, for example `1.1.1.1:53`. Default: the system resolver.
- `cert_storage_path`: Directory for certificates, ACME account data and acme-dns credentials. A relative path is relative to the directory of the configuration file. Default `.lego`.
- `challenge_timeout`: Time to wait for the DNS challenge, as a duration such as `10m` or `5m30s`. Default `10m`.
- `http_timeout`: Timeout of a request to the ACME server, as a duration. Default `30s`.
- `auto_domains`: The certificates of automatic mode, with the keys below.
- `auto_domains.grace_days`: Renew a certificate that expires within this many days. Default 30.
- `auto_domains.certs`: A map from certificate name to its definition. Each definition has `domains`, a list of domain names whose first entry is the common name, and an optional `key_type` that overrides the global one.

```yaml
email: "hostmaster@example.com"
acme_server: "https://acme-v02.api.letsencrypt.org/directory"
acme_dns_server: "https://acme-dns.example.com"
key_type: "ec256"
cert_storage_path: ".lego"
auto_domains:
  grace_days: 30
  certs:
    web:
      domains:
        - example.com
        - "*.example.com"
    grafana:
      key_type: "rsa2048"
      domains:
        - grafana.internal.example.com
```

# OPTIONS

- `-config <file>`: Configuration file. Default `config.yaml` in the current directory.
- `-auto`: Automatic mode: process the certificates of the `auto_domains` section.
- `-quiet`: In automatic mode, log only errors, warnings and the certificates that changed.
- `-debug`: Log at level `debug`.
- `-log-level <level>`: Log level: `debug`, `info`, `warn` or `error`. Default `info`. Overrides `-debug` and `-quiet`.
- `-log-format <format>`: Log format: `go` (plain lines with timestamps), `emoji`, `color` or `ascii`. Default `emoji` on a terminal and `go` otherwise.
- `-print-config-template`: Print a configuration template to standard output and exit.
- `-version`: Print the version, the Go version and the platform, and exit.
- `-h, -help`: Print a usage summary and exit.

# EXIT STATUS

- `0`: All certificates are current, or the run printed DNS records to add.
- `1`: An error occurred, for example an invalid configuration, a CNAME record that points elsewhere, or a refusal from the ACME server.

# FILES

Paths below are relative to `cert_storage_path`.

- `certificates/<cert-name>.crt`: The certificate with its chain.
- `certificates/<cert-name>.key`: The private key of the certificate, mode 0600.
- `certificates/<cert-name>.issuer.crt`: The certificate of the issuer.
- `certificates/<cert-name>.json`: Metadata of the certificate.
- `acme-dns-accounts.json`: The acme-dns credentials per domain.
- `accounts/<acme-server-host>/`: The ACME account registration and its key.

# EXAMPLES

Write a configuration template and edit it:

```sh
go-acme-dns-manager -print-config-template > config.yaml
```

Request a certificate named `web` for two names:

```sh
go-acme-dns-manager -config config.yaml web@example.com,www.example.com
```

The first run prints the records to add and exits:

```text
===== REQUIRED DNS CHANGES =====
Add the following CNAME records to your DNS:

; example.com, www.example.com
_acme-challenge.example.com. IN CNAME 1234abcd-0000-0000-0000-000000000000.acme-dns.example.com.
```

After the records are in the zone, the same command requests the certificate.

Request several certificates, the last with an EC key:

```sh
go-acme-dns-manager web@example.com,www.example.com mail.example.com api@api.example.com/key_type=ec384
```

Renew the configured certificates every night from cron:

```cron
30 3 * * * /usr/bin/go-acme-dns-manager -auto -quiet -config /etc/go-acme-dns-manager/config.yaml
```

# AUTHORS

Tobias Oetiker <tobi@oetiker.ch>,
Claude (Anthropic).

# REPORTING BUGS

<https://github.com/oetiker/go-acme-dns-manager/issues>

# COPYRIGHT

Copyright (c) 2024-2026 OETIKER+PARTNER AG.
Released under the MIT licence, see
<https://github.com/oetiker/go-acme-dns-manager/blob/main/LICENSE>.

# SEE ALSO

Project home: <https://github.com/oetiker/go-acme-dns-manager>

acme-dns: <https://github.com/joohoi/acme-dns>
