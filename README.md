# domain-probe-exporter

A Prometheus exporter that collects domain registration data (creation and expiration dates) via WHOIS and exposes it as Prometheus metrics.

> ⚠️ **Early-stage project. Not production-ready.**
>
> This exporter is a work in progress. It is functional enough for lab experiments and personal use, but it has known limitations that make it unsuitable for production monitoring right now. Use at your own risk.

## Features

- WHOIS lookup for a configurable list of domains
- Two Prometheus gauges: `domain_created_at` and `domain_expires_at` (both as Unix timestamps)
- Per-domain failure counter: `domain_probe_errors_total`
- Internationalized domain name (IDN) support — Cyrillic and other non-ASCII names are automatically converted to Punycode before the query
- Per-domain custom WHOIS server override
- In-memory TTL cache to avoid hammering WHOIS servers on every scrape
- YAML configuration
- Structured logging via logrus

## Metrics

| Metric | Type | Labels | Description |
|---|---|---|---|
| `domain_created_at` | Gauge | `domain` | Domain creation date, as Unix timestamp (seconds) |
| `domain_expires_at` | Gauge | `domain` | Domain expiration date, as Unix timestamp (seconds) |
| `domain_probe_errors_total` | Counter | `domain` | Total number of failed WHOIS probes |

The `domain` label contains the **original** domain name as written in the config — including Cyrillic, e.g. `инсайдер.рф`. Punycode is used only internally for the WHOIS query.

### Example queries

Domains expiring within the next 30 days:

```promql
(domain_expires_at - time()) / 86400 < 30
```

Domains already expired:

```promql
domain_expires_at < time()
```

## Configuration

By default the exporter reads `config.yml` from the current working directory. A different path can be passed with `--config=/path/to/config.yml`.

```yaml
domains:
  - name: "example.com"
    # whois_server is optional; omit to let the library pick a server
  - name: "сайт.рф"
    whois_server: "whois.tcinet.ru"
  - name: "example.ru"
    whois_server: "whois.tcinet.ru"

# Optional, defaults shown
timeout: 10s
cache_ttl: 1h
port: "9093"
```

### Fields

| Field | Type | Required | Default | Description |
|---|---|---|---|---|
| `domains[].name` | string | yes | — | Domain name. May contain non-ASCII characters. |
| `domains[].whois_server` | string | no | auto | WHOIS server hostname. If empty, `likexian/whois` picks a server automatically based on the TLD. For `.рф`, `.ru`, `.su` you must set this to `whois.tcinet.ru`. |
| `timeout` | duration | no | `10s` | WHOIS query timeout. |
| `cache_ttl` | duration | no | `1h` | How long a successful WHOIS result is cached before the next lookup. |
| `port` | string | no | `9093` | Port the HTTP server listens on. |

Domain names **must be unique** in the config; duplicates are rejected at startup.

## Usage

### Build

```bash
go build -o domain-probe-exporter .
```

Or install directly from the repository:

```bash
go install github.com/DenisHikk/domain-probe-exporter@latest
```

### Run

`config.yml` is loaded from the current working directory and is not tracked in git. Create it from the example before starting:

```bash
cp config.example.yml config.yml
./domain-probe-exporter
```

To use another config file:

```bash
./domain-probe-exporter --config=/path/to/config.yml
```

The exporter listens on `:9093` and exposes metrics at `/metrics`.

```bash
curl http://localhost:9093/metrics | grep domain_
```

Example output:

```
# HELP domain_created_at Domain created at
# TYPE domain_created_at gauge
domain_created_at{domain="insidercontrol.ru"} 1.705747617e+09
domain_created_at{domain="инсайдер.рф"} 1.564758181e+09

# HELP domain_expires_at Domain expires at
# TYPE domain_expires_at gauge
domain_expires_at{domain="insidercontrol.ru"} 1.800444417e+09
domain_expires_at{domain="инсайдер.рф"} 1.817215381e+09
```

### Prometheus configuration

```yaml
scrape_configs:
  - job_name: 'domain-probe'
    scrape_interval: 1h       # WHOIS data changes slowly; hourly is plenty
    static_configs:
      - targets: ['localhost:9093']
```

## How it works

1. On startup a background refresher starts fetching domain data. It checks the cache, and for every missing or expired entry:
   - If the domain is IDN (contains non-ASCII characters), it is converted to Punycode via `idna.ToASCII`.
   - A WHOIS query is issued via `likexian/whois`, bounded by `timeout`.
   - The raw response is parsed by the matching parser (TCI for `.ru`/`.рф`/`.su`, UZINFOCOM for `.uz`, and a generic gTLD parser).
   - Results are cached for `cache_ttl`.
2. The refresher re-runs every minute, or twice per `cache_ttl` when the TTL is shorter, so cached entries are renewed before they expire.
3. Prometheus calls `/metrics`; `Collect` only reads the cache, so scrapes never block on WHOIS servers.

## Known Limitations

This project is **not production-ready**. Specifically:

- **Parsers cover a limited set of zones.** TCI (`.ru`, `.рф`, `.su`), UZINFOCOM (`.uz`) and a generic gTLD format (`Creation Date:` / `Registry Expiry Date:`) are supported. Domains in other zones will produce no metrics until a dedicated parser is added.
- **No config hot-reload.** Adding or removing a domain requires a restart.
- **Errors are logged and counted, but still mean missing data.** A failing domain increments `domain_probe_errors_total`, while its date gauges go stale until a refresh succeeds; the counter resets when the exporter restarts.
- **In-memory cache only.** The cache is lost on restart and its size is bounded by the number of configured domains.
- **No authentication or TLS.** The metrics endpoint is plain HTTP with no access control. Do not expose it to untrusted networks.

## Dependencies

- [`github.com/likexian/whois`](https://github.com/likexian/whois) — WHOIS client
- [`github.com/prometheus/client_golang`](https://github.com/prometheus/client_golang) — Prometheus client
- [`golang.org/x/net/idna`](https://pkg.go.dev/golang.org/x/net/idna) — IDN to Punycode conversion
- [`gopkg.in/yaml.v3`](https://pkg.go.dev/gopkg.in/yaml.v3) — YAML parser
- [`github.com/sirupsen/logrus`](https://github.com/sirupsen/logrus) — logging

## License

[MIT](LICENSE)
