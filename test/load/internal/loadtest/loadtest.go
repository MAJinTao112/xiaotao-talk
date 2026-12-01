package loadtest

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"text/tabwriter"
	"time"
)

// Operation performs one request. It returns a scenario name and an empty
// error kind on success. Error kinds should be stable labels such as
// "transport_error" rather than full error strings, so reports stay bounded.
type Operation func(ctx context.Context, workerID int, iteration uint64) (scenario, errorKind string)

type Collector struct {
	maxSamples int

	success atomic.Int64
	failed  atomic.Int64
	totalNS atomic.Int64
	maxNS   atomic.Int64

	mu        sync.Mutex
	latencies []int64
	dropped   int64
	errors    map[string]int64
}

func NewCollector(maxSamples int) *Collector {
	return &Collector{
		maxSamples: maxSamples,
		errors:     make(map[string]int64),
	}
}

func (c *Collector) Record(latency time.Duration, errorKind string) {
	if latency < 0 {
		latency = 0
	}
	ns := latency.Nanoseconds()
	c.totalNS.Add(ns)
	for {
		current := c.maxNS.Load()
		if ns <= current || c.maxNS.CompareAndSwap(current, ns) {
			break
		}
	}

	if errorKind == "" {
		c.success.Add(1)
	} else {
		c.failed.Add(1)
	}

	c.mu.Lock()
	if c.maxSamples <= 0 || len(c.latencies) < c.maxSamples {
		c.latencies = append(c.latencies, ns)
	} else {
		c.dropped++
	}
	if errorKind != "" {
		c.errors[errorKind]++
	}
	c.mu.Unlock()
}

type Suite struct {
	maxSamples int
	total      *Collector
	mu         sync.RWMutex
	scenarios  map[string]*Collector
}

func NewSuite(maxSamples int) *Suite {
	return &Suite{
		maxSamples: maxSamples,
		total:      NewCollector(maxSamples),
		scenarios:  make(map[string]*Collector),
	}
}

func (s *Suite) Record(scenario string, latency time.Duration, errorKind string) {
	if scenario == "" {
		scenario = "unknown"
	}
	s.total.Record(latency, errorKind)

	s.mu.RLock()
	collector := s.scenarios[scenario]
	s.mu.RUnlock()
	if collector == nil {
		s.mu.Lock()
		collector = s.scenarios[scenario]
		if collector == nil {
			collector = NewCollector(s.maxSamples)
			s.scenarios[scenario] = collector
		}
		s.mu.Unlock()
	}
	collector.Record(latency, errorKind)
}

type Report struct {
	Total             int64            `json:"total"`
	Success           int64            `json:"success"`
	Failed            int64            `json:"failed"`
	ErrorRatePercent  float64          `json:"error_rate_percent"`
	RequestsPerSecond float64          `json:"requests_per_second"`
	SuccessPerSecond  float64          `json:"success_per_second"`
	AverageMS         float64          `json:"average_ms"`
	P50MS             float64          `json:"p50_ms"`
	P90MS             float64          `json:"p90_ms"`
	P95MS             float64          `json:"p95_ms"`
	P99MS             float64          `json:"p99_ms"`
	MaxMS             float64          `json:"max_ms"`
	Samples           int              `json:"samples"`
	DroppedSamples    int64            `json:"dropped_samples"`
	Errors            map[string]int64 `json:"errors,omitempty"`
}

func (c *Collector) Report(duration time.Duration) Report {
	success := c.success.Load()
	failed := c.failed.Load()
	total := success + failed

	c.mu.Lock()
	values := append([]int64(nil), c.latencies...)
	dropped := c.dropped
	errorsByKind := make(map[string]int64, len(c.errors))
	for key, value := range c.errors {
		errorsByKind[key] = value
	}
	c.mu.Unlock()
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })

	seconds := duration.Seconds()
	if seconds <= 0 {
		seconds = 1
	}
	report := Report{
		Total:             total,
		Success:           success,
		Failed:            failed,
		RequestsPerSecond: float64(total) / seconds,
		SuccessPerSecond:  float64(success) / seconds,
		P50MS:             percentileMS(values, 50),
		P90MS:             percentileMS(values, 90),
		P95MS:             percentileMS(values, 95),
		P99MS:             percentileMS(values, 99),
		MaxMS:             float64(c.maxNS.Load()) / float64(time.Millisecond),
		Samples:           len(values),
		DroppedSamples:    dropped,
		Errors:            errorsByKind,
	}
	if total > 0 {
		report.ErrorRatePercent = float64(failed) / float64(total) * 100
		report.AverageMS = float64(c.totalNS.Load()) / float64(total) / float64(time.Millisecond)
	}
	return report
}

func percentileMS(sorted []int64, percentile float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	index := int((percentile/100)*float64(len(sorted))+0.999999999) - 1
	if index < 0 {
		index = 0
	}
	if index >= len(sorted) {
		index = len(sorted) - 1
	}
	return float64(sorted[index]) / float64(time.Millisecond)
}

func (s *Suite) Reports(duration time.Duration) map[string]Report {
	reports := map[string]Report{"total": s.total.Report(duration)}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for name, collector := range s.scenarios {
		reports[name] = collector.Report(duration)
	}
	return reports
}

func Print(title string, duration time.Duration, reports map[string]Report) {
	fmt.Printf("\n%s (duration=%s)\n", title, duration.Round(time.Millisecond))
	w := tabwriter.NewWriter(os.Stdout, 2, 4, 2, ' ', 0)
	fmt.Fprintln(w, "SCENARIO\tTOTAL\tSUCCESS\tFAILED\tERROR%\tQPS\tP50(ms)\tP95(ms)\tP99(ms)\tMAX(ms)")
	names := make([]string, 0, len(reports))
	for name := range reports {
		if name != "total" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	names = append([]string{"total"}, names...)
	for _, name := range names {
		report := reports[name]
		fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\n",
			name,
			report.Total,
			report.Success,
			report.Failed,
			report.ErrorRatePercent,
			report.RequestsPerSecond,
			report.P50MS,
			report.P95MS,
			report.P99MS,
			report.MaxMS,
		)
	}
	_ = w.Flush()

	for _, name := range names {
		if len(reports[name].Errors) > 0 {
			fmt.Printf("%s errors: %v\n", name, reports[name].Errors)
		}
	}
}

type JSONResult struct {
	Suite     string                 `json:"suite"`
	CreatedAt time.Time              `json:"created_at"`
	Duration  string                 `json:"duration"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Reports   map[string]Report      `json:"reports"`
}

func WriteJSON(path, suite string, duration time.Duration, metadata map[string]interface{}, reports map[string]Report) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(JSONResult{
		Suite:     suite,
		CreatedAt: time.Now(),
		Duration:  duration.String(),
		Metadata:  metadata,
		Reports:   reports,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// Run executes a fixed-concurrency load phase. All workers start together and
// continue until duration elapses. Results canceled by the phase deadline are
// ignored so the final cancellation does not inflate the failure rate.
func Run(duration time.Duration, concurrency, maxSamples int, operation Operation) (*Suite, time.Duration) {
	if concurrency < 1 {
		concurrency = 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	suite := NewSuite(maxSamples)
	startGate := make(chan struct{})
	var workers sync.WaitGroup
	for workerID := 0; workerID < concurrency; workerID++ {
		workers.Add(1)
		go func(id int) {
			defer workers.Done()
			<-startGate
			var iteration uint64
			for {
				select {
				case <-ctx.Done():
					return
				default:
				}

				started := time.Now()
				scenario, errorKind := operation(ctx, id, iteration)
				latency := time.Since(started)
				iteration++
				if ctx.Err() != nil && errorKind != "" {
					return
				}
				suite.Record(scenario, latency, errorKind)
			}
		}(workerID)
	}

	started := time.Now()
	close(startGate)
	workers.Wait()
	return suite, time.Since(started)
}
