# internal/report

This package turns drift results into user-facing output.

## Files

`console.go` renders a human-readable terminal report.

`json.go` renders a machine-readable JSON report.

## What It Receives

The report package receives `drift.ResourceDrift` values after extraction, AWS fetching, normalization, and comparison are complete.

It does not know how Terraform state was parsed or how AWS was queried.

## Console Report

The console report is meant for people running the CLI directly. It shows:

- state path
- region
- total resources scanned
- drifted count
- per-resource status
- field differences
- tag differences

## JSON Report

The JSON report is meant for saving to a file or feeding into another tool. It uses the same `ScanReport` structure as the console report, so both output modes describe the same scan result.

## Why Reporting Is Separate

Keeping reporting separate means scan logic does not become tangled with formatting. Future outputs such as CSV, SARIF, or HTML can be added without changing extraction or comparison code.
