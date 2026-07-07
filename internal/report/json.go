package report

import "encoding/json"

func RenderJSON(report ScanReport) ([]byte, error) {
	return json.MarshalIndent(report, "", "  ")
}
