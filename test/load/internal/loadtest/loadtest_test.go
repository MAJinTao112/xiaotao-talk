package loadtest

import (
	"testing"
	"time"
)

func TestCollectorReport(t *testing.T) {
	collector := NewCollector(10)
	collector.Record(10*time.Millisecond, "")
	collector.Record(20*time.Millisecond, "")
	collector.Record(30*time.Millisecond, "timeout")

	report := collector.Report(time.Second)
	if report.Total != 3 || report.Success != 2 || report.Failed != 1 {
		t.Fatalf("unexpected counters: %+v", report)
	}
	if report.P50MS != 20 || report.P95MS != 30 || report.MaxMS != 30 {
		t.Fatalf("unexpected latency report: %+v", report)
	}
	if report.Errors["timeout"] != 1 {
		t.Fatalf("unexpected errors: %+v", report.Errors)
	}
}

func TestSuiteSeparatesScenarios(t *testing.T) {
	suite := NewSuite(10)
	suite.Record("user", time.Millisecond, "")
	suite.Record("message", 2*time.Millisecond, "business_error")

	reports := suite.Reports(time.Second)
	if reports["total"].Total != 2 || reports["user"].Success != 1 || reports["message"].Failed != 1 {
		t.Fatalf("unexpected reports: %+v", reports)
	}
}
