# SampleSvc (`pvtr-sample-plugin`)

A minimal sample [Privateer (`pvtr`)](https://github.com/privateerproj/pvtr) plugin built with `pvtr generate-plugin` and [`privateer-sdk`](https://github.com/privateerproj/privateer-sdk) to evaluate a local repository against selected [OSPS Baseline](https://baseline.openssf.org/) requirements.

## Implemented Checks

| Requirement | Applicability | Step | What It Checks |
| --- | --- | --- | --- |
| `OSPS-VM-01.01` | `maturity-2`, `maturity-3` | `CheckCVDPolicy` | Checks `SECURITY.md` (or `.github/SECURITY.md`) for coordinated vulnerability disclosure / response language |
| `OSPS-VM-02.01` | `maturity-1` | `CheckSecurityContacts` | Checks `SECURITY.md` (or `.github/SECURITY.md`) for security contact / advisory details |

Remaining requirements in `evaluation_plans/evaluation_plans.go` use `reusable_steps.NotImplemented` (`NotRun`).

## Quick Start

### 1. Build & Test

```bash
go test -v ./...
go vet ./...
go build -o SampleSvc .        # Windows: go build -o SampleSvc.exe .
```

### 2. Install Locally with `pvtr`

```bash
pvtr install --local ./SampleSvc      # Windows: pvtr install --local .\SampleSvc.exe
pvtr list --installed
```

### 3. Configure & Run

Copy `example-config.yml` to `config.yml`, verify the `plugin:` name matches `pvtr list --installed` (on Windows local installs include `.exe`, e.g. `local/SampleSvc.exe`), and run:

```bash
pvtr run -c config.yml -l info
```

### 4. Debug & Benchmark

```bash
# Direct plugin debug run
./SampleSvc debug -c config.yml --target my-repo -l info

# Performance breakdown
pvtr benchmark ./SampleSvc --target my-repo -c config.yml
```
