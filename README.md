# SampleSvc (`pvtr-sample-plugin`)

A sample [Privateer (`pvtr`)](https://github.com/privateerproj/pvtr) security compliance plugin written in Go using [`privateer-sdk`](https://github.com/privateerproj/privateer-sdk) and [`go-gemara`](https://github.com/gemaraproj/go-gemara).

Point it at any local repository folder (`repo_path`) and it evaluates the repository's security documentation against selected [OpenSSF OSPS Baseline](https://baseline.openssf.org/) controls, outputting structured results in YAML, JSON, SARIF, or Gemara format.

---

## How It Works

1. **Collect repository data (`data/data_collection.go`)** — Validates `repo_path` is an existing directory and searches for a security policy file in order:
   1. `SECURITY.md`
   2. `security.md`
   3. `.github/SECURITY.md`
   4. `.github/security.md`
2. **Evaluate OSPS Baseline controls (`evaluation_plans/`)** — Executes the registered checks in `Suite_osps_baseline` against the loaded repository payload.
3. **Emit structured reports (`main.go`)** — Produces evaluation logs and results (`evaluation_results/<target>/`) via `privateer-sdk`.

---

## Implemented Checks

| Requirement | Applicability | Step | What It Verifies |
| --- | --- | --- | --- |
| `OSPS-VM-01.01` | `maturity-2`, `maturity-3` | `CheckCVDPolicy` | Checks the security policy file for coordinated vulnerability disclosure / response language (`disclosure`, `vulnerabilit`, or `response`) |
| `OSPS-VM-02.01` | `maturity-1` | `CheckSecurityContacts` | Checks the security policy file for security contact or advisory details (`@`, `advisories`, or `security`) |

The remaining 12 OSPS Baseline requirements in `evaluation_plans/evaluation_plans.go` use `reusable_steps.NotImplemented` and report `NotRun` until implemented.

---

## Project Structure

```text
.
├── main.go                                 # Plugin entrypoint, catalog embedding, and CLI wiring
├── main_test.go                            # End-to-end tests for version & debug runs
├── data/
│   ├── data_collection.go                  # Validates repo_path and loads SECURITY.md
│   ├── data_collection_test.go             # Loader unit tests
│   └── catalogs/
│       └── catalog_osps_baseline_.yaml     # Embedded OSPS Baseline control catalog
├── evaluation_plans/
│   ├── evaluation_plans.go                 # Maps catalog requirement IDs to assessment steps
│   ├── evaluation_plans_test.go            # Verifies suite wiring against real fixtures
│   └── reusable_steps/
│       ├── steps.go                        # CheckCVDPolicy, CheckSecurityContacts, NotImplemented
│       └── steps_test.go                   # Step unit tests
├── testdata/
│   ├── sample-repo/SECURITY.md             # Passing repository fixture
│   └── empty-repo/README.md                # Failing repository fixture (no SECURITY.md)
├── example-config.yml                      # Sample Privateer configuration
└── TESTING.md                              # Detailed Go testing guide
```

---

## Quick Start

### Prerequisites

- **Go** (see `go.mod` for the toolchain version)
- **Privateer CLI (`pvtr`)** *(optional — only needed for `pvtr install`, `pvtr run`, and `pvtr benchmark`)*

### 1. Run Locally Without `pvtr` (Fastest)

You can run the plugin directly in debug mode using the bundled `example-config.yml` and `testdata/sample-repo`:

```bash
go run . debug -c example-config.yml --target my-repo -l info
```

Expected output:

```text
Running in debug mode
... [INFO]  OSPS-VM-01.01: Found vulnerability disclosure policy in SECURITY.md
... [INFO]  OSPS-VM-02.01: Found security contact details in SECURITY.md
... [INFO]  > my-repo_osps-baseline: 2 Passed, 0 Warnings, 0 Failed, 9 Possible
```

To scan another local repository, copy `example-config.yml` to `config.yml`, update `vars.repo_path` to your repository path, and run:

```bash
go run . debug -c config.yml --target my-repo -l info
```

### 2. Build the Binary

```bash
# Linux / macOS
go build -o SampleSvc .

# Windows (PowerShell)
go build -o SampleSvc.exe .
```

Verify the binary:

```bash
./SampleSvc version
./SampleSvc debug -c example-config.yml --target my-repo -l info
```

### 3. Install & Run with `pvtr`

```bash
# Linux / macOS
pvtr install --local ./SampleSvc

# Windows (PowerShell)
pvtr install --local .\SampleSvc.exe

# Confirm the exact installed plugin name
pvtr list --installed
```

Copy `example-config.yml` to `config.yml`, make sure `targets.<name>.plugin` matches the name reported by `pvtr list --installed` (on Windows local installs include `.exe`, e.g., `local/SampleSvc.exe`), then run:

```bash
pvtr run -c config.yml -l info
```

Benchmarking:

```bash
pvtr benchmark ./SampleSvc --target my-repo -c config.yml
```

---

## Configuration

Example (`example-config.yml`):

```yaml
loglevel: info
write-directory: evaluation_results
write: true
output: yaml # yaml, json, sarif, or gemara
targets:
  my-repo:
    plugin: local/SampleSvc
    policy:
      catalogs:
        - osps-baseline
      applicability:
        - maturity-1
        - maturity-2
    vars:
      repo_path: ./testdata/sample-repo
```

- **`vars.repo_path`** *(required)*: Path to the local repository directory to evaluate.
- **`policy.applicability`**: Controls which maturity levels from the embedded OSPS Baseline catalog are evaluated (`maturity-1`, `maturity-2`, `maturity-3`).
- **`output`**: Report format (`yaml`, `json`, `sarif`, or `gemara`), written under `write-directory`.

---

## Testing & Verification

Run formatting, static analysis, and tests with coverage:

```bash
gofmt -l .
go vet ./...
go test -v ./... -coverprofile coverage.out -covermode count
go tool cover -func=coverage.out
```

The CI build workflow (`.github/workflows/build.yaml`) enforces a **70% minimum statement coverage** gate. See [TESTING.md](TESTING.md) for additional testing conventions and IDE setup.

---

## Extending with New Checks

1. **Collect additional repo signals** in `data/data_collection.go` by adding fields to `Payload` and loading them inside `Loader`.
2. **Implement a step function** in `evaluation_plans/reusable_steps/steps.go` matching:
   ```go
   func MyCheck(payload data.Payload) (gemara.Result, string, gemara.ConfidenceLevel)
   ```
3. **Wire it up** in `evaluation_plans/evaluation_plans.go` by replacing `reusable_steps.NotImplemented` for the target requirement ID, then add unit tests in `steps_test.go` and `evaluation_plans_test.go`.
