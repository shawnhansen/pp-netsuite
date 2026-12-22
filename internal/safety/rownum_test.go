package safety

import (
	"strings"
	"testing"
)

func TestRownumBesideSortOrAggregateWarns(t *testing.T) {
	cases := map[string]bool{
		"SELECT id FROM t WHERE ROWNUM <= 10 ORDER BY total DESC":                    true,
		"SELECT SUM(total) FROM t WHERE ROWNUM <= 1000":                              true,
		"SELECT x FROM (SELECT x FROM t WHERE ROWNUM <= 5 GROUP BY x) WHERE x = 1":   true,
		"SELECT * FROM (SELECT id FROM t ORDER BY total DESC) WHERE ROWNUM <= 10":    false,
		"SELECT * FROM (SELECT SUM(total) s FROM t GROUP BY id) WHERE ROWNUM <= 10":  false,
		"SELECT NVL(total, 0) FROM t WHERE ROWNUM <= 10":                             false,
		"SELECT id FROM t WHERE ROWNUM <= 10 AND note = 'please order by Friday'":    false,
		"WITH a AS (SELECT id FROM t ORDER BY id) SELECT id FROM a WHERE ROWNUM < 9": false,
	}
	for sql, want := range cases {
		report := Check(sql)
		got := false
		for _, finding := range report.Findings {
			got = got || strings.HasPrefix(finding.Message, "ROWNUM filters before")
		}
		if got != want {
			t.Errorf("Check(%q) warned = %v, want %v", sql, got, want)
		}
		if !report.OK {
			t.Errorf("Check(%q) must stay a warning, not an error", sql)
		}
	}
}
