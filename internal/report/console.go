package report

import (
	"fmt"
	"io"

	"driftlens/internal/drift"
)

type ScanReport struct {
	StatePath      string                `json:"state_path"`
	Region         string                `json:"region"`
	TotalResources int                   `json:"total_resources"`
	DriftedCount   int                   `json:"drifted_count"`
	Results        []drift.ResourceDrift `json:"results"`
}

func NewScanReport(statePath, region string, results []drift.ResourceDrift) ScanReport {
	report := ScanReport{
		StatePath:      statePath,
		Region:         region,
		TotalResources: len(results),
		Results:        results,
	}
	for _, result := range results {
		if result.Drifted {
			report.DriftedCount++
		}
	}
	return report
}

func PrintConsole(w io.Writer, report ScanReport) {
	fmt.Fprintf(w, "DriftLens scan\n")
	fmt.Fprintf(w, "State: %s\n", report.StatePath)
	fmt.Fprintf(w, "Region: %s\n", report.Region)
	fmt.Fprintf(w, "Resources: %d, drifted: %d\n\n", report.TotalResources, report.DriftedCount)

	for _, result := range report.Results {
		resource := result.Resource
		fmt.Fprintf(w, "%s.%s (%s)\n", resource.Type, resource.Name, resource.ID)

		if result.Missing {
			fmt.Fprintf(w, "  DRIFT: resource is missing in AWS\n\n")
			continue
		}
		if !result.Drifted {
			fmt.Fprintf(w, "  OK: no drift detected\n\n")
			continue
		}

		fmt.Fprintf(w, "  DRIFT detected\n")
		for _, field := range result.Fields {
			fmt.Fprintf(w, "  - %s: state=%q aws=%q\n", field.Field, field.Desired, field.Actual)
		}
		for _, tag := range result.Tags {
			fmt.Fprintf(w, "  - tag.%s: state=%q aws=%q\n", tag.Key, tag.Desired, tag.Actual)
		}
		fmt.Fprintln(w)
	}
}
