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
var rownumPattern = regexp.MustCompile(`(?i)\brownum\b`)
var afterRownumPattern = regexp.MustCompile(`(?i)\b(order\s+by|group\s+by|(sum|count|avg|min|max)\s*\()`)
var subqueryPattern = regexp.MustCompile(`(?i)^\(\s*(select|with)\b`)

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

	for _, scope := range selectScopes(clean) {
		if rownumPattern.MatchString(scope) && afterRownumPattern.MatchString(scope) {
			report.Findings = append(report.Findings, Finding{
				Severity: "warning",
				Message:  "ROWNUM filters before ORDER BY, GROUP BY and aggregates at the same level, so this returns arbitrary rows or partial totals; sort or aggregate in a subquery and apply ROWNUM outside, or use --limit",
			})
			break
		}
	}

	return report
}

// selectScopes returns the text of each SELECT without the text of its
// subqueries. Function parentheses stay with the SELECT that contains them.
func selectScopes(sql string) []string {
	scopes := []*strings.Builder{{}}
	stack := []int{0}
	for i, ch := range sql {
		current := stack[len(stack)-1]
		switch ch {
		case '(':
			scopes[current].WriteRune(ch)
			if subqueryPattern.MatchString(sql[i:]) {
				scopes = append(scopes, &strings.Builder{})
				current = len(scopes) - 1
			}
			stack = append(stack, current)
		case ')':
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
			scopes[stack[len(stack)-1]].WriteRune(ch)
		default:
			scopes[current].WriteRune(ch)
		}
	}
	texts := make([]string, len(scopes))
	for i, scope := range scopes {
		texts[i] = scope.String()
	}
	return texts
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
