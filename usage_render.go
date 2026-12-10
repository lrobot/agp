package main

import (
	"fmt"
	"strconv"
	"strings"
)

// ---- plain text ------------------------------------------------------------

const usageBarWidth = 20

// formatUsageText renders the human-readable report.
func formatUsageText(r usageReport) string {
	var out strings.Builder

	fmt.Fprintf(&out, "account  %s", r.Account)
	if r.Email != "" {
		fmt.Fprintf(&out, " (%s)", r.Email)
	}
	out.WriteString("\n")
	if r.Plan != "" {
		fmt.Fprintf(&out, "plan     %s\n", r.Plan)
	}
	if r.Project != "" {
		fmt.Fprintf(&out, "project  %s\n", r.Project)
	}
	if r.Endpoint != "" {
		fmt.Fprintf(&out, "endpoint %s\n", r.Endpoint)
	}
	fmt.Fprintf(&out, "fetched  %s\n", r.Fetched)

	if len(r.Groups) > 0 {
		for _, group := range r.Groups {
			out.WriteString("\n")
			out.WriteString(group.Name + "\n")
			if group.Description != "" {
				fmt.Fprintf(&out, "  (%s)\n", group.Description)
			}
			for _, bucket := range group.Buckets {
				fmt.Fprintf(&out, "  %s %s: %s left\n",
					progressBar(bucket.RemainingFraction), bucket.Name, formatPercent(bucket.RemainingPercent))
				if bucket.ResetIn != "" {
					fmt.Fprintf(&out, "  resets in %s\n", bucket.ResetIn)
				}
			}
		}
	} else if len(r.Errors) == 0 {
		out.WriteString("\nno quota groups returned\n")
	}

	if len(r.Models) > 0 {
		out.WriteString("\nmodels\n")
		for _, model := range r.Models {
			line := fmt.Sprintf("  %-28s %s %6s left", model.ID, progressBar(model.RemainingFraction), formatPercent(model.RemainingPercent))
			if model.ResetIn != "" {
				line += ", resets " + model.ResetIn
			}
			if flags := modelFlags(model); flags != "" {
				line += "  [" + flags + "]"
			}
			out.WriteString(line + "\n")
		}
	}

	if len(r.Errors) > 0 {
		out.WriteString("\nwarnings\n")
		for _, notice := range r.Errors {
			fmt.Fprintf(&out, "  %s: %s\n", notice.Scope, notice.Message)
		}
	}

	return out.String()
}

// progressBar draws a fixed-width bar; unknown values render as question marks.
func progressBar(fraction float64) string {
	if fraction <= 0 && fraction != 0 {
		return "[" + strings.Repeat("?", usageBarWidth) + "]"
	}
	filled := int(fraction*usageBarWidth + 0.5)
	if filled < 0 {
		filled = 0
	}
	if filled > usageBarWidth {
		filled = usageBarWidth
	}
	return "[" + strings.Repeat("#", filled) + strings.Repeat("-", usageBarWidth-filled) + "]"
}

// formatPercent prints one decimal place, or an integer when it lands exactly.
func formatPercent(p float64) string {
	if p == float64(int64(p)) {
		return strconv.FormatInt(int64(p), 10) + "%"
	}
	return strconv.FormatFloat(p, 'f', 1, 64) + "%"
}

func modelFlags(m usageModel) string {
	flags := make([]string, 0, 3)
	if m.Recommended {
		flags = append(flags, "recommended")
	}
	if m.Thinking {
		flags = append(flags, "thinking")
	}
	if m.Images {
		flags = append(flags, "images")
	}
	return strings.Join(flags, ",")
}

// ---- YAML ------------------------------------------------------------------

// usageYAML renders the report as YAML. The encoder is deliberately tiny: the
// report is a fixed shape, and agp ships without third-party dependencies.
func usageYAML(r usageReport) string {
	var b strings.Builder

	writeYAMLKV(&b, 0, "account", yamlScalar(r.Account))
	writeYAMLKV(&b, 0, "email", yamlScalar(r.Email))
	if r.Plan != "" {
		writeYAMLKV(&b, 0, "plan", yamlScalar(r.Plan))
	}
	if r.Project != "" {
		writeYAMLKV(&b, 0, "project_id", yamlScalar(r.Project))
	}
	if r.Endpoint != "" {
		writeYAMLKV(&b, 0, "endpoint", yamlScalar(r.Endpoint))
	}
	writeYAMLKV(&b, 0, "fetched_at", yamlScalar(r.Fetched))
	if r.Live {
		writeYAMLKV(&b, 0, "live", "true")
	}

	if len(r.Groups) == 0 {
		b.WriteString("groups: []\n")
	} else {
		b.WriteString("groups:\n")
		for _, group := range r.Groups {
			fmt.Fprintf(&b, "  - name: %s\n", yamlScalar(group.Name))
			if group.Description != "" {
				writeYAMLKV(&b, 4, "description", yamlScalar(group.Description))
			}
			if len(group.Buckets) == 0 {
				writeYAMLKV(&b, 4, "buckets", "[]")
				continue
			}
			writeYAMLKV(&b, 4, "buckets", "")
			for _, bucket := range group.Buckets {
				fmt.Fprintf(&b, "      - id: %s\n", yamlScalar(bucket.ID))
				writeYAMLKV(&b, 8, "name", yamlScalar(bucket.Name))
				if bucket.Window != "" {
					writeYAMLKV(&b, 8, "window", yamlScalar(bucket.Window))
				}
				writeYAMLKV(&b, 8, "remaining_fraction", yamlNumber(bucket.RemainingFraction))
				writeYAMLKV(&b, 8, "remaining_percent", yamlNumber(bucket.RemainingPercent))
				if bucket.ResetTime != "" {
					writeYAMLKV(&b, 8, "reset_time", yamlScalar(bucket.ResetTime))
				}
				if bucket.ResetIn != "" {
					writeYAMLKV(&b, 8, "reset_in", yamlScalar(bucket.ResetIn))
				}
				if bucket.ResetInSeconds != 0 {
					writeYAMLKV(&b, 8, "reset_in_seconds", strconv.FormatInt(bucket.ResetInSeconds, 10))
				}
			}
		}
	}

	if len(r.Models) > 0 {
		b.WriteString("models:\n")
		for _, model := range r.Models {
			fmt.Fprintf(&b, "  - id: %s\n", yamlScalar(model.ID))
			if model.Name != "" {
				writeYAMLKV(&b, 4, "name", yamlScalar(model.Name))
			}
			writeYAMLKV(&b, 4, "remaining_fraction", yamlNumber(model.RemainingFraction))
			writeYAMLKV(&b, 4, "remaining_percent", yamlNumber(model.RemainingPercent))
			if model.ResetTime != "" {
				writeYAMLKV(&b, 4, "reset_time", yamlScalar(model.ResetTime))
			}
			if model.ResetIn != "" {
				writeYAMLKV(&b, 4, "reset_in", yamlScalar(model.ResetIn))
			}
			if model.Recommended {
				writeYAMLKV(&b, 4, "recommended", "true")
			}
			if model.Thinking {
				writeYAMLKV(&b, 4, "thinking", "true")
			}
			if model.Images {
				writeYAMLKV(&b, 4, "images", "true")
			}
		}
	}

	if len(r.Errors) > 0 {
		b.WriteString("errors:\n")
		for _, notice := range r.Errors {
			fmt.Fprintf(&b, "  - scope: %s\n", yamlScalar(notice.Scope))
			writeYAMLKV(&b, 4, "message", yamlScalar(notice.Message))
		}
	}

	return b.String()
}

// writeYAMLKV writes "key: value"; an empty value starts a nested block.
func writeYAMLKV(b *strings.Builder, indent int, key, value string) {
	b.WriteString(strings.Repeat(" ", indent))
	b.WriteString(key)
	b.WriteString(":")
	if value != "" {
		b.WriteString(" ")
		b.WriteString(value)
	}
	b.WriteString("\n")
}

// yamlNumber prints numbers without exponent or trailing zeros.
func yamlNumber(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// yamlScalar quotes anything that is not an unambiguously plain string.
func yamlScalar(s string) string {
	if s == "" {
		return `""`
	}
	if isPlainYAML(s) {
		return s
	}
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}

// isPlainYAML reports whether a string can be emitted without quotes: it must
// start with a letter and contain no YAML-significant characters or reserved
// words that a parser would coerce.
func isPlainYAML(s string) bool {
	if s[0] < 'A' || (s[0] > 'Z' && s[0] < 'a') || s[0] > 'z' {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == ' ', r == '.', r == '_', r == '-', r == '/', r == '(', r == ')':
		default:
			return false
		}
	}
	switch strings.ToLower(s) {
	case "true", "false", "null", "yes", "no", "on", "off", "y", "n":
		return false
	}
	return true
}

// ---- multi-account text ----------------------------------------------------

// formatUsageTable renders one row per account, with a column per quota window.
func formatUsageTable(all usageAllReport) string {
	var out strings.Builder

	columns := bucketColumns(all.Accounts)

	headers := make([]string, 0, len(columns)+3)
	headers = append(headers, "account", "live")
	headers = append(headers, columns...)
	headers = append(headers, "plan")

	rows := make([][]string, 0, len(all.Accounts))
	for _, report := range all.Accounts {
		row := make([]string, 0, len(columns)+3)
		row = append(row, report.Account)
		if report.Live {
			row = append(row, "*")
		} else {
			row = append(row, "")
		}
		for _, column := range columns {
			row = append(row, bucketCell(report, column))
		}
		plan := report.Plan
		if plan == "" {
			plan = "-"
		}
		row = append(row, plan)
		rows = append(rows, row)
	}

	widths := make([]int, len(headers))
	for i, header := range headers {
		widths[i] = len(header)
	}
	for _, row := range rows {
		for i, cell := range row {
			if len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	writeRow := func(cells []string) {
		var line strings.Builder
		for i, cell := range cells {
			if i > 0 {
				line.WriteString("  ")
			}
			padded := cell
			// Percentages and the live marker read better right-aligned.
			if i > 0 && i < len(columns)+2 {
				padded = strings.Repeat(" ", widths[i]-len(cell)) + cell
			} else {
				padded = cell + strings.Repeat(" ", widths[i]-len(cell))
			}
			line.WriteString(padded)
		}
		out.WriteString(strings.TrimRight(line.String(), " ") + "\n")
	}

	writeRow(headers)
	for _, row := range rows {
		writeRow(row)
	}

	out.WriteString("\nfetched " + all.FetchedAt + "  (* = live credential)\n")

	if notices := collectNotices(all.Accounts); len(notices) > 0 {
		out.WriteString("\nwarnings\n")
		for _, line := range notices {
			out.WriteString("  " + line + "\n")
		}
	}

	return out.String()
}

// bucketColumns returns the union of bucket ids, in first-seen order.
func bucketColumns(reports []usageReport) []string {
	seen := make(map[string]bool, 4)
	columns := make([]string, 0, 4)
	for _, report := range reports {
		for _, group := range report.Groups {
			for _, bucket := range group.Buckets {
				if seen[bucket.ID] {
					continue
				}
				seen[bucket.ID] = true
				columns = append(columns, bucket.ID)
			}
		}
	}
	return columns
}

// bucketCell renders one percentage, or "-" when the account lacks that window.
func bucketCell(report usageReport, column string) string {
	for _, group := range report.Groups {
		for _, bucket := range group.Buckets {
			if bucket.ID == column {
				return formatPercent(bucket.RemainingPercent)
			}
		}
	}
	return "-"
}

// collectNotices flattens per-account warnings into "account: scope: message".
func collectNotices(reports []usageReport) []string {
	var lines []string
	for _, report := range reports {
		for _, notice := range report.Errors {
			lines = append(lines, report.Account+": "+notice.Scope+": "+notice.Message)
		}
	}
	return lines
}

// ---- multi-account YAML ----------------------------------------------------

// usageAllYAML renders the multi-account report. Each account reuses the same
// field names as the single-account output, nested under "accounts".
func usageAllYAML(all usageAllReport) string {
	var b strings.Builder
	writeYAMLKV(&b, 0, "fetched_at", yamlScalar(all.FetchedAt))
	if len(all.Accounts) == 0 {
		b.WriteString("accounts: []\n")
		return b.String()
	}
	b.WriteString("accounts:\n")
	for _, report := range all.Accounts {
		body := usageYAML(report)
		lines := strings.Split(strings.TrimRight(body, "\n"), "\n")
		for i, line := range lines {
			if i == 0 {
				fmt.Fprintf(&b, "  - %s\n", line)
				continue
			}
			b.WriteString("    " + line + "\n")
		}
	}
	return b.String()
}
