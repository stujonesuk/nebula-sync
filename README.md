# nebula-sync

## About this fork

This is a fork of [lovelaze/nebula-sync](https://github.com/lovelaze/nebula-sync).
The changes in this fork are predominantly AI-generated and include fixes
adapted from or inspired by contributions in other forks and outstanding
upstream pull requests. The upstream project and its contributors provide
the foundation for this work.

With thanks to the contributors to these forks:

- [Manoj7ar/nebula-sync](https://github.com/Manoj7ar/nebula-sync), for the
  selective-sync include-path fix ([upstream PR #289](https://github.com/lovelaze/nebula-sync/pull/289)).
- [mirfalltnixein/nebula-sync](https://github.com/mirfalltnixein/nebula-sync),
  for running gravity on replicas only ([upstream PR #278](https://github.com/lovelaze/nebula-sync/pull/278)).
- [lbellows/nebula-sync](https://github.com/lbellows/nebula-sync), for the
  concurrency, scheduler recovery, HTTP client, timeout, retry, and response
  handling improvements ([fork pull requests](https://github.com/lbellows/nebula-sync/pulls?q=is%3Apr+is%3Amerged)).
- [clayoster/nebula-sync](https://github.com/clayoster/nebula-sync),
  [joewesch/nebula-sync](https://github.com/joewesch/nebula-sync), and
  [ianfriend/nebula-sync](https://github.com/ianfriend/nebula-sync), for
  documentation ideas in upstream PRs
  [#207](https://github.com/lovelaze/nebula-sync/pull/207),
  [#142](https://github.com/lovelaze/nebula-sync/pull/142), and
  [#292](https://github.com/lovelaze/nebula-sync/pull/292).

Dependency and CI updates were informed by the upstream Renovate pull requests.
Changes were adapted rather than necessarily cherry-picked verbatim.

[![Release version](https://img.shields.io/github/v/release/stujonesuk/nebula-sync)](https://github.com/stujonesuk/nebula-sync/releases/latest)
[![Tests](https://img.shields.io/github/actions/workflow/status/stujonesuk/nebula-sync/go.yml?branch=main&label=tests)](https://github.com/stujonesuk/nebula-sync/actions/workflows/go.yml?query=branch%3Amain)
![Go version](https://img.shields.io/github/go-mod/go-version/stujonesuk/nebula-sync)

Synchronize Pi-hole v6.x configuration to replicas.

This project is not a part of the [official Pi-hole project](https://github.com/pi-hole), but uses the api provided by Pi-hole instances to perform the synchronization actions.

## Features
- **Full sync**: Use Pi-hole Teleporter for full synchronization.
- **Selective sync**: Selective feature synchronization.
- **Cron schedule**: Run on cron schedule.

## Installation


### Linux/OSX binary
Download binary from the [latest release](https://github.com/stujonesuk/nebula-sync/releases/latest) or build from source:
```bash
git clone https://github.com/stujonesuk/nebula-sync.git
cd nebula-sync
go build -o nebula-sync .
```

Run binary:
```bash
# run
./nebula-sync run

# read envs from file
./nebula-sync run --env-file .env
```

### Docker Compose (recommended)

```yaml
---
services:
  nebula-sync:
    image: ghcr.io/stujonesuk/nebula-sync:latest
    container_name: nebula-sync
    restart: unless-stopped
    environment:
    - PRIMARY=http://ph1.example.com|password
    - REPLICAS=http://ph2.example.com|password,http://ph3.example.com|password
    - FULL_SYNC=true
    - RUN_GRAVITY=true
    - CRON=0 * * * *
```

### Unstable ARMv7 images

Each push to `main` builds an ARMv7-only image at
`ghcr.io/stujonesuk/nebula-sync:unstable`. The same image is also tagged with
the short commit hash, for example `ghcr.io/stujonesuk/nebula-sync:a96763f`.
These development images do not create a release and may be less stable than
the release images.

### Docker CLI

```bash
docker run --rm \
  --name nebula-sync \
  -e PRIMARY="http://ph1.example.com|password" \
  -e REPLICAS="http://ph2.example.com|password" \
  -e FULL_SYNC=true \
  -e RUN_GRAVITY=true \
  ghcr.io/stujonesuk/nebula-sync:latest
```

## Examples
Env and docker-compose examples can be found [here](https://github.com/stujonesuk/nebula-sync/tree/main/examples)

## Configuration

The following environment variables can be specified:

### Required Environment Variables

| Name      | Default | Example                                          | Description                                              |
|-----------|---------|--------------------------------------------------|----------------------------------------------------------|
| `PRIMARY` | n/a     | `http://ph1.example.com\|password`                       | Specifies the primary Pi-hole configuration              |
| `REPLICAS`| n/a     | `http://ph2.example.com\|password,http://ph3.example.com\|password` | Specifies the list of replica Pi-hole configurations     |
| `FULL_SYNC` | n/a   | `true`                                           | Specifies whether to perform a full synchronization      |

For a Pi-hole configured without an API password, keep the `|` delimiter with
an empty password, for example `PRIMARY=http://ph1.example.com|` or
`REPLICAS=http://ph2.example.com|,http://ph3.example.com|`.

> **Note:** When `FULL_SYNC=true`, the system will perform a full Teleporter import/export from the primary Pi-hole to the replicas. This will synchronize all settings and configurations.

> **Docker secrets:** `PRIMARY` and `REPLICAS` environment variables support Docker secrets when defined as `PRIMARY_FILE` and `REPLICAS_FILE`. See note regarding default user and Docker secrets example below.

### Optional Environment Variables

| Name                               | Default | Example         | Description                                        |
|------------------------------------|---------|-----------------|----------------------------------------------------|
| `CRON`                             | n/a     | `0 * * * *`     | Specifies the cron schedule for synchronization    |
| `RUN_GRAVITY`                      | false   | true            | Runs gravity on the replicas after syncing         |
| `HEALTHCHECK_PORT`                 | 8080    | 8081            | Port for the health listener and built-in healthcheck (1-65535) |
| `TZ`                               | n/a     | `Europe/London` | Specifies the timezone for logs and cron           |
| `CLIENT_SKIP_TLS_VERIFICATION`     | false   | true            | Skips TLS certificate verification                 |
| `CLIENT_RETRY_DELAY_SECONDS`       | 1       | 5               | Seconds to delay between connection attempts       |
| `CLIENT_TIMEOUT_SECONDS`           | 20      | 60              | Http client timeout in seconds                     |
| `CLIENT_LONG_TIMEOUT_SECONDS`      | 300     | 900             | Whole-request timeout for Teleporter and gravity operations |
| `DEBUG`                            | disabled | `true`          | Enable HTTP request and response diagnostics on stdout |

`DEBUG` is enabled only by the exact value `true`; it is separate from
`NS_DEBUG` and `SYNC_CONFIG_DEBUG`. It logs outgoing Pi-hole, webhook and
health-check requests, response status and headers, transport errors, and body
bytes as they are read (quoted and escaped, including binary data). Each
exchange has an ID for correlating its lines. Streaming bodies are not read
ahead; a body closed before EOF is reported as such. For non-success responses
with a request deadline, DEBUG reads any remaining body on close (unless a read
is already in progress) so that error details are available; this can delay
closing until the client timeout.

**Warning:** DEBUG output is not redacted and can contain passwords, session
tokens, webhook credentials, configuration, and complete Teleporter archives.
It can be very large. Enable it only temporarily, restrict access to stdout logs,
and remove or sanitize logs before sharing them.

If gravity or a Teleporter operation exceeds its timeout, it may be retried;
set the long timeout high enough for the largest operation on your instances.
Pi-hole and webhook clients reject HTTP redirects. Pi-hole JSON responses are
limited to 16 MiB and Teleporter downloads to 128 MiB.

When `CRON` is configured, an initial sync failure is logged and the scheduler
continues, retrying at the next scheduled time. The healthcheck remains
unhealthy until a sync succeeds. Without `CRON`, a failed sync exits with an
error.

The health listener starts when the API is enabled and `CRON` is configured.
For Docker, set `HEALTHCHECK_PORT` in the container environment: the built-in
healthcheck is a separate process and cannot see values loaded only via
`run --env-file`.

The scratch image includes the system CA bundle used by Go for HTTPS
verification. To trust an additional CA, provide a PEM bundle that includes
the desired roots via Go's `SSL_CERT_FILE` environment variable or install the
CA in the image's certificate bundle. TLS verification remains enabled by
default for Pi-hole and webhook connections.

Pi-hole and webhook HTTP clients respect Go's `HTTP_PROXY`, `HTTPS_PROXY`, and
`NO_PROXY` environment variables. Configure `NO_PROXY` for local Pi-hole hosts
that should be contacted directly. Pi-hole URLs ending in `/admin` or
`/admin/login` are normalized to the server root.

To run the Linux scratch-image CA integration test, build the image and run:

```bash
docker build -t nebula-sync-ca-test:local .
SCRATCH_CA_TEST_IMAGE=nebula-sync-ca-test:local go test ./e2e -run '^TestScratchImage'
```

The test uses Docker host networking and verifies both trusted and untrusted
TLS endpoints with the production executable and copied CA bundle.

> **Note:** The following optional settings apply only if `FULL_SYNC=false`. They allow for granular control of synchronization if a full sync is not wanted.

| Name                              | Default | Description                            |
|-----------------------------------|---------|----------------------------------------|
| `SYNC_CONFIG_DNS`                  | false   | Synchronize DNS settings               |
| `SYNC_CONFIG_DHCP`                 | false   | Synchronize DHCP settings              |
| `SYNC_CONFIG_NTP`                  | false   | Synchronize NTP settings               |
| `SYNC_CONFIG_RESOLVER`             | false   | Synchronize resolver settings          |
| `SYNC_CONFIG_DATABASE`             | false   | Synchronize database settings          |
| `SYNC_CONFIG_MISC`                 | false   | Synchronize miscellaneous settings     |
| `SYNC_CONFIG_DEBUG`                | false   | Synchronize debug settings             |
| `SYNC_GRAVITY_DHCP_LEASES`         | false   | Synchronize DHCP leases                |
| `SYNC_GRAVITY_GROUP`               | false   | Synchronize groups                     |
| `SYNC_GRAVITY_AD_LIST`             | false   | Synchronize ad lists                   |
| `SYNC_GRAVITY_AD_LIST_BY_GROUP`    | false   | Synchronize ad lists by group          |
| `SYNC_GRAVITY_DOMAIN_LIST`         | false   | Synchronize domain lists               |
| `SYNC_GRAVITY_DOMAIN_LIST_BY_GROUP`| false   | Synchronize domain lists by group      |
| `SYNC_GRAVITY_CLIENT`              | false   | Synchronize clients                    |
| `SYNC_GRAVITY_CLIENT_BY_GROUP`     | false   | Synchronize clients by group           |


#### Config filters
> Allows including or excluding specific config keys.\
**Note:** `The SYNC_CONFIG_*_INCLUDE` and `SYNC_CONFIG_*_EXCLUDE` settings are mutually exclusive within each section. Additionally, config filters are only applied if `FULL_SYNC=false`.\
Config keys are relative to the section and are **case sensitive**. For example, the key `dns.upstreams` should be referred to as `upstreams`, and `dns.cache.size` should be referred to as `cache.size`.

| Name                              | Example                    | Description                                     |
|-----------------------------------|----------------------------|-------------------------------------------------|
| `SYNC_CONFIG_DNS_INCLUDE`         | upstreams,interface        | DNS config keys to include                     |
| `SYNC_CONFIG_DNS_EXCLUDE`         | upstreams,interface        | DNS config keys to exclude                     |
| `SYNC_CONFIG_DHCP_INCLUDE`        | active,start               | DHCP config keys to include                    |
| `SYNC_CONFIG_DHCP_EXCLUDE`        | active,start               | DHCP config keys to exclude                    |
| `SYNC_CONFIG_NTP_INCLUDE`         | ipv4,sync                  | NTP config keys to include                     |
| `SYNC_CONFIG_NTP_EXCLUDE`         | ipv4,sync                  | NTP config keys to exclude                     |
| `SYNC_CONFIG_RESOLVER_INCLUDE`    | resolveIPv4,networkNames   | Resolver config keys to include                |
| `SYNC_CONFIG_RESOLVER_EXCLUDE`    | resolveIPv4,networkNames   | Resolver config keys to exclude                |
| `SYNC_CONFIG_DATABASE_INCLUDE`    | DBimport,maxDBdays         | Database config keys to include                |
| `SYNC_CONFIG_DATABASE_EXCLUDE`    | DBimport,maxDBdays         | Database config keys to exclude                |
| `SYNC_CONFIG_MISC_INCLUDE`        | nice,delay_startup         | Misc config keys to include                    |
| `SYNC_CONFIG_MISC_EXCLUDE`        | nice,delay_startup         | Misc config keys to exclude                    |
| `SYNC_CONFIG_DEBUG_INCLUDE`       | database,networking        | Debug config keys to include                   |
| `SYNC_CONFIG_DEBUG_EXCLUDE`       | database,networking        | Debug config keys to exclude                   |

### Webhooks

Nebula Sync can invoke webhooks depending if a sync succeeded or failed. URL is required for the webhook to trigger. Both success and failure webhooks use the same enviroment variable pattern. Webhooks have a timeout of 10 seconds.

> **Note:** Replace `<OUTCOME>` with either `SUCCESS` or `FAILURE`.

| Name                                 | Default | Example                            | Description |
|--------------------------------------|---------|------------------------------------|-------------|
| `WEBHOOK_SYNC_<OUTCOME>_URL`            | n/a     | `https://www.example.com/webhook`  | URL to invoke for the webhook |
| `WEBHOOK_SYNC_<OUTCOME>_METHOD`         | `POST`  | `GET`                              | The HTTP method for the webhook |
| `WEBHOOK_SYNC_<OUTCOME>_BODY`           | n/a     | `this is my webhook body`          | The body of the webhook request |
| `WEBHOOK_SYNC_<OUTCOME>_HEADERS`        | n/a     | `header1:foo,header2:bar`          | HTTP headers to set for the webhook request in the format `key:value` separated by comma. Any whitespace will be used verbatim, no string trimming. |

Additionally, you can skip TLS verification for all webhooks if necessary:

| Name                                            | Default | Example         | Description                                        |
|-------------------------------------------------|---------|-----------------|----------------------------------------------------|
| `WEBHOOK_CLIENT_SKIP_TLS_VERIFICATION`     | false   | true            | Skips TLS certificate verification                 |

#### Integration examples:

##### healthcheck.io:

```
WEBHOOK_SYNC_SUCCESS_URL=https://hc-ping.com/{your-slug-or-guid-here}
WEBHOOK_SYNC_FAILURE_URL=https://hc-ping.com/{your-slug-or-guid-here}/fail
```

##### Apprise:

```
WEBHOOK_SYNC_FAILURE_URL=http://localhost:8080/notify
WEBHOOK_SYNC_FAILURE_BODY=urls=mailto://user:pass@gmail.com&body=test message
```

##### A service that needs JSON:

```
WEBHOOK_SYNC_FAILURE_URL=https://www.example.com/notify.json
WEBHOOK_SYNC_FAILURE_BODY={"hello":"world"}
WEBHOOK_SYNC_FAILURE_HEADERS=Content-Type:application/json
```

## Notes / Known issues

### Default user of Docker container / Docker secrets example
By default, the Docker container runs as user `1001`. If you are using Docker secrets, the user that is running the container will need read permissions to the files that the Docker secrets reference. If the user does not have the right permissions you will receive an error `Failed to initialize service error="open /run/secrets/primary: permission denied"`. To avoid this error, either make sure to `chown 1001 ./your/secretfiles && chmod 400 ./your/secretfiles` or use the [`user` directive in Docker Compose](https://docs.docker.com/reference/compose-file/services/#user) to change the user that the container runs as to a user of your choice - and then make sure to update your secret files' ownership to that user. In the example [docker-compose-with-secrets.yml](examples/docker-compose-with-secrets.yml), user `1234` owns `./secrets/primary.txt` and `./secrets/replicas.txt` and both have `-r--------` permissions.

### App passwords and authentication errors
When using Pi-hole's app passwords ("Configure app password" in the Web interface / API settings page) with nebula-sync, enable the Pi-hole setting `webserver.api.app_sudo` on the `PRIMARY` and `REPLICAS` servers. Teleporter export on the primary and import on replicas require this permission. To configure it, perform one of the following on each instance:
- From the command line, execute `sudo pihole-FTL --config webserver.api.app_sudo true`.
- From the Pi-hole web UI, go to Settings -> All Settings. Toggle the "Modified settings / All settings" slider in the upper right to show "All settings". Choose the "Webserver and API" section. Check the "Enabled" box under `webserver.api.app_sudo` and then click "Save & Apply".
- With the text editor of your choice, edit the `/etc/pihole/pihole.toml` file. Find the `app_sudo = false` line under `[webserver.api]` and modify it to read `app_sudo = true`. Save the file and restart the pihole-FTL service.


## Disclaimer

This project is an unofficial, community-maintained project and is not affiliated with the [official Pi-hole project](https://github.com/pi-hole). It aims to add sync/replication features not available in the core Pi-hole product but operates independently of Pi-hole LLC. Although tested across various environments, using any software from the Internet involves inherent risks. See the [license](https://github.com/stujonesuk/nebula-sync/blob/main/LICENSE) for more details.

Pi-hole and the Pi-hole logo are [registered trademarks](https://pi-hole.net/trademark-rules-and-brand-guidelines) of Pi-hole LLC.
