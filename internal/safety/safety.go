package safety

import (
	"fmt"
	"regexp"
	"strings"
)

var blockedKeywordPattern = regexp.MustCompile(`(?i)\b(insert|update|delete|merge|upsert|create|alter|drop|truncate|grant|revoke|call|execute)\b`)
var leadingReadPattern = regexp.MustCompile(`(?i)^\s*(select|with)\b`)
var boundPattern = regexp.MustCompile(`(?i)\b(rownum|fetch\s+first|offset\s+\d+\s+rows)\b`)
var orderByPattern = regexp.MustCompile(`(?i)\border\s+by\b`)

// HasOrderBy reports whether the query has an ORDER BY (ignoring comments and
// string literals). A stable sort is required for correct multi-page offset
// pagination; without it NetSuite may return duplicate or missing rows.
func HasOrderBy(sql string) bool {
	return orderByPattern.MatchString(stripCommentsAndStrings(sql))
}

type Finding struct {
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type Report struct {
	OK       bool      `json:"ok"`
	Findings []Finding `json:"findings"`
}

func NormalizeSQL(sql string) string {
	return strings.Join(strings.Fields(sql), " ")
}

func Check(sql string) Report {
	clean := stripCommentsAndStrings(sql)
	report := Report{OK: true}

	if !leadingReadPattern.MatchString(clean) {
		report.OK = false
		report.Findings = append(report.Findings, Finding{
			Severity: "error",
			Message:  "SuiteQL must start with SELECT or WITH",
		})
	}

	if hasMultipleStatements(clean) {
		report.OK = false
		report.Findings = append(report.Findings, Finding{
			Severity: "error",
			Message:  "multiple statements are not allowed",
		})
	}

	if match := blockedKeywordPattern.FindString(clean); match != "" {
		report.OK = false
		report.Findings = append(report.Findings, Finding{
			Severity: "error",
			Message:  fmt.Sprintf("write or DDL keyword is not allowed: %s", strings.ToUpper(match)),
		})
	}

	if !boundPattern.MatchString(clean) {
		report.Findings = append(report.Findings, Finding{
			Severity: "warning",
			Message:  "query text has no ROWNUM/FETCH FIRST bound; the CLI will still enforce --limit at the REST pagination layer",
		})
	}

	return report
}

func RequireReadOnly(sql string) error {
	report := Check(sql)
	for _, finding := range report.Findings {
		if finding.Severity == "error" {
			return fmt.Errorf("unsafe SuiteQL: %s", finding.Message)
		}
	}
	return nil
}

func stripCommentsAndStrings(sql string) string {
	var out strings.Builder
	runes := []rune(sql)
	for i := 0; i < len(runes); i++ {
		ch := runes[i]
		if ch == '-' && i+1 < len(runes) && runes[i+1] == '-' {
			for i < len(runes) && runes[i] != '\n' {
				i++
			}
			out.WriteRune(' ')
			continue
		}
		if ch == '/' && i+1 < len(runes) && runes[i+1] == '*' {
			i += 2
			for i+1 < len(runes) && !(runes[i] == '*' && runes[i+1] == '/') {
				i++
			}
			i++
			out.WriteRune(' ')
			continue
		}
		if ch == '\'' || ch == '"' {
			quote := ch
			out.WriteRune(' ')
			for i+1 < len(runes) {
				i++
				if runes[i] == quote {
					if quote == '\'' && i+1 < len(runes) && runes[i+1] == '\'' {
						i++
						continue
					}
					break
				}
			}
			continue
		}
		out.WriteRune(ch)
	}
	return out.String()
}

func hasMultipleStatements(sql string) bool {
	trimmed := strings.TrimSpace(sql)
	trimmed = strings.TrimSuffix(trimmed, ";")
	return strings.Contains(trimmed, ";")
}
