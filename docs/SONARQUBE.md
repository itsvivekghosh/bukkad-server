# SonarQube setup — Bhukkad Backend

## What is versioned here vs. in SonarQube

| Artifact | Location |
|----------|----------|
| Analysis properties (sources, exclusions, report paths) | `sonar-project.properties` (repo root) |
| Coverage profile (merged, per-module) | produced by `scripts/test-coverage.sh` → `coverage.out` |
| JUnit XML reports | `reports/test-report-*.xml` (CI, `RUN_JUNIT=1`) |
| **Quality gate definition** | **Server-side only** — provisioned by `scripts/sonar-setup.sh` |

## One-time setup

```bash
export SONAR_HOST_URL=https://sonar.example.com
export SONAR_TOKEN=<admin-token>          # Administration > Security > Tokens
./scripts/sonar-setup.sh                    # creates gate + conditions + associates project
```

The script is idempotent: if the gate already exists it reuses it and any
duplicate conditions are skipped. It creates the gate **“Bhukkad 100% Coverage”**:

| Metric | Condition (fail when…) |
|--------|--------------------------|
| Coverage | < 100 |
| Coverage on New Code | < 100 |
| Duplicated Lines Density | ≥ 3% |
| … on New Code | ≥ 3% |
| Maintainability / Reliability / Security ratings (new code) | worse than A |
| New Vulnerabilities | > 0 |

> Note: rating metrics are encoded 1=A … 5=E, so “worse than A” is `GT 1`.

## Manual alternative (SonarQube UI)

1. **Quality Gates → Create** → name it `Bhukkad 100% Coverage`, add the conditions above.
2. **Administration → Projects → bhukkad-backend → Project Quality Gate** → select the gate.
3. Optionally mark it as the default gate for new projects.

## Running analysis locally

```bash
./scripts/test-coverage.sh                 # unit tests + merged coverage.out
SONAR_HOST_URL=… SONAR_TOKEN=… sonar-scanner   # requires sonar-scanner installed
```

## URL/branches

- `sonar.newCode.referenceBranch=main` — PR gates measure new code against `main`.
- The CI workflow (`.github/workflows/ci-cd.yml`) runs the scanner only when
  `SONAR_TOKEN`/`SONAR_HOST_URL` secrets are configured; otherwise it reports
  coverage as an artifact and skips the gate (see workflow comments).

## Honest status

Overall coverage is **not yet 100%** across all modules (see
`SERVICE_TEST_PLAN.md`); the gate above will therefore fail on overall
coverage until the remaining service/platform tests land. The *new-code*
100% condition is enforceable immediately on PRs.
