package review

import "testing"

func TestSeverityStringAndWeight(t *testing.T) {
    t.Parallel()
    if SeverityLow.String() != "LOW" || SeverityLow.Weight() != 1 {
        t.Fatalf("LOW mismatch")
    }
    if SeverityMedium.String() != "MEDIUM" || SeverityMedium.Weight() != 5 {
        t.Fatalf("MEDIUM mismatch")
    }
    if SeverityHigh.String() != "HIGH" || SeverityHigh.Weight() != 20 {
        t.Fatalf("HIGH mismatch")
    }
    if SeverityCritical.String() != "CRITICAL" || SeverityCritical.Weight() != 40 {
        t.Fatalf("CRITICAL mismatch")
    }
}

func TestParseSeverity(t *testing.T) {
    t.Parallel()
    cases := []struct{
        in string
        out Severity
    }{
        {"LOW", SeverityLow},
        {"MEDIUM", SeverityMedium},
        {"HIGH", SeverityHigh},
        {"CRITICAL", SeverityCritical},
    }
    for _, c := range cases {
        got, err := ParseSeverity(c.in)
        if err != nil || got != c.out { t.Fatalf("parse %s failed: %v", c.in, err) }
    }
    if _, err := ParseSeverity("UNKNOWN"); err == nil {
        t.Fatalf("expected error for unknown severity")
    }
}

func TestSeverityCountsScoreAndStatus(t *testing.T) {
    t.Parallel()
    sc := SeverityCounts{Critical: 0, High: 0, Medium: 0, Low: 0}
    if sc.CalculateScore() != 100 || sc.DetermineStatus() != StatusApproved {
        t.Fatalf("expected perfect score approved")
    }
    sc = SeverityCounts{Critical: 1}
    if sc.DetermineStatus() != StatusBlocked {
        t.Fatalf("expected blocked when critical > 0")
    }
    // With only one HIGH, score = 80 => Approved
    sc = SeverityCounts{Critical: 0, High: 1, Medium: 0, Low: 0}
    if sc.DetermineStatus() != StatusApproved {
        t.Fatalf("expected approved when score == 80 and no critical")
    }
    // Lower score with medium findings should be conditional
    sc = SeverityCounts{Critical: 0, High: 1, Medium: 1, Low: 0}
    if sc.DetermineStatus() != StatusConditional {
        t.Fatalf("expected conditional when score between 60 and 79")
    }
}
