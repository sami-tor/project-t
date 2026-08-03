# internal/types

Domain types shared across the Project-T platform.

## Purpose

Defines the canonical indicator-of-compromise (IOC) classifications, verdicts,
severities, Traffic Light Protocol (TLP) sharing labels, and the
`NormalizedRecord` structure used throughout the data plane.

## Architecture

Layer 0 leaf package — no internal dependencies. Must not import any other
`internal/` package.

## Types

### Enums (string-typed)

- `IOCType` — `ipv4`, `ipv6`, `domain`, `url`, `email`, `md5`, `sha1`, `sha256`
- `Verdict` — `benign`, `suspicious`, `malicious`, `unknown`
- `Severity` — `info`, `low`, `medium`, `high`, `critical`
- `TLP` — `clear`, `green`, `amber`, `red`

### Validation

- `IsValidIOCType(t IOCType) bool`
- `IsValidVerdict(v Verdict) bool`
- `IsValidSeverity(s Severity) bool`
- `IsValidTLP(t TLP) bool`

### Structs

- `IOC` — `Type IOCType`, `Value string`, `Raw string`
- `Scores` — `Threat`, `Confidence`, `Reputation`, `Evidence float64`
- `NormalizedRecord` — the canonical enriched record carrying an `IOC`,
  `Verdict`, `Severity`, `Confidence`, `Scores`, and operational flags
  (`Stale`, `NeedsHumanReview`, `DegradedComponents`).

## Usage

```go
import "github.com/project-t/projectt/internal/types"

rec := types.NormalizedRecord{
    IOC:      types.IOC{Type: types.IOCTypeIPv4, Value: "203.0.113.10"},
    Verdict:  types.VerdictMalicious,
    Severity: types.SeverityHigh,
}
if !types.IsValidVerdict(rec.Verdict) {
    return errors.New("invalid verdict")
}
```
