package metrics

import (
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/bayking/yggdrasil/pkg/testrunner"
)

type Manager struct {
	testsTotal        *prometheus.CounterVec
	testDuration      *prometheus.HistogramVec
	collectionsActive prometheus.Gauge
	jobsQueued        prometheus.Gauge
	errorsTotal       *prometheus.CounterVec
	
	responseTime      *prometheus.HistogramVec
	responseTimes     *prometheus.GaugeVec
	httpStatusCodes   *prometheus.CounterVec
	assertionsTotal   *prometheus.CounterVec
	
	executorCapacity  *prometheus.GaugeVec
	schedulerStats    *prometheus.GaugeVec
}

func NewManager() *Manager {
	return &Manager{
		testsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "yggdrasil_tests_total",
				Help: "Total number of test executions",
			},
			[]string{"collection", "status"},
		),
		
		testDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "yggdrasil_test_duration_seconds",
				Help:    "Test execution duration in seconds",
				Buckets: prometheus.ExponentialBuckets(1, 2, 10), // 1s to ~17min
			},
			[]string{"collection"},
		),
		
		collectionsActive: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "yggdrasil_collections_active",
				Help: "Number of active collections",
			},
		),
		
		jobsQueued: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "yggdrasil_scheduler_jobs_queued",
				Help: "Number of queued scheduler jobs",
			},
		),
		
		errorsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "yggdrasil_errors_total",
				Help: "Total number of errors by type",
			},
			[]string{"collection", "type"},
		),
		
		responseTime: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "yggdrasil_newman_response_time_seconds",
				Help:    "HTTP response time in seconds",
				Buckets: prometheus.ExponentialBuckets(0.001, 2, 12), // 1ms to ~4s
			},
			[]string{"collection", "method", "status_code"},
		),
		
		responseTimes: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "yggdrasil_newman_response_times",
				Help: "Response time statistics from Newman",
			},
			[]string{"collection", "stat"}, // stat: avg, min, max
		),
		
		httpStatusCodes: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "yggdrasil_newman_http_status_total",
				Help: "HTTP response status codes",
			},
			[]string{"collection", "code", "method"},
		),
		
		assertionsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "yggdrasil_newman_assertions_total",
				Help: "Test assertions by result",
			},
			[]string{"collection", "result"}, // result: passed, failed
		),
		
		executorCapacity: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "yggdrasil_executor_capacity",
				Help: "Executor capacity metrics",
			},
			[]string{"type"}, // type: used, total
		),
		
		schedulerStats: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "yggdrasil_scheduler_stats",
				Help: "Scheduler statistics",
			},
			[]string{"stat"}, // stat: total_jobs, active_jobs
		),
	}
}

func (m *Manager) RecordTestResult(result *testrunner.TestResult) {
	if result == nil {
		return
	}

	collectionName := result.Name
	if collectionName == "" {
		collectionName = result.ID
	}

	status := string(result.Status)
	
	m.testsTotal.WithLabelValues(collectionName, status).Inc()
	
	if result.Duration > 0 {
		m.testDuration.WithLabelValues(collectionName).Observe(result.Duration.Seconds())
	}

	switch result.Status {
	case testrunner.StatusError, testrunner.StatusTimeout:
		errorType := string(result.Status)
		m.errorsTotal.WithLabelValues(collectionName, errorType).Inc()
	case testrunner.StatusFailed:
		m.errorsTotal.WithLabelValues(collectionName, "test_failure").Inc()
	}

	m.assertionsTotal.WithLabelValues(collectionName, "passed").Add(float64(result.Summary.Passed))
	m.assertionsTotal.WithLabelValues(collectionName, "failed").Add(float64(result.Summary.Failed))
	
	if result.Details != nil {
		m.recordNewmanMetrics(collectionName, result)
	}
}

func (m *Manager) recordNewmanMetrics(collection string, result *testrunner.TestResult) {
	if timings, ok := result.Details["timings"]; ok {
		if timingMap, ok := timings.(map[string]interface{}); ok {
			if avg, ok := timingMap["responseAverage"].(float64); ok {
				m.responseTimes.WithLabelValues(collection, "avg").Set(avg / 1000.0) // ms to s
			}
			if min, ok := timingMap["responseMin"].(float64); ok {
				m.responseTimes.WithLabelValues(collection, "min").Set(min / 1000.0)
			}
			if max, ok := timingMap["responseMax"].(float64); ok {
				m.responseTimes.WithLabelValues(collection, "max").Set(max / 1000.0)
			}
		}
	}

	if executions, ok := result.Details["executions"]; ok {
		if execList, ok := executions.([]interface{}); ok {
			for _, exec := range execList {
				if execMap, ok := exec.(map[string]interface{}); ok {
					m.recordExecutionMetrics(collection, execMap)
				}
			}
		}
	}
}

func (m *Manager) recordExecutionMetrics(collection string, execution map[string]interface{}) {
	var method string
	var statusCode string
	var responseTime float64

	if request, ok := execution["request"].(map[string]interface{}); ok {
		if m, ok := request["method"].(string); ok {
			method = m
		}
	}

	if response, ok := execution["response"].(map[string]interface{}); ok {
		if code, ok := response["code"].(float64); ok {
			statusCode = strconv.Itoa(int(code))
		}
		if respTime, ok := response["time"].(float64); ok {
			responseTime = respTime / 1000.0 // ms to s
		}
	}

	if method != "" && statusCode != "" {
		m.httpStatusCodes.WithLabelValues(collection, statusCode, method).Inc()
		
		if responseTime > 0 {
			m.responseTime.WithLabelValues(collection, method, statusCode).Observe(responseTime)
		}
	}
}

func (m *Manager) UpdateActiveCollections(count int) {
	m.collectionsActive.Set(float64(count))
}

func (m *Manager) UpdateJobsQueued(count int) {
	m.jobsQueued.Set(float64(count))
}

func (m *Manager) UpdateExecutorCapacity(used, total int) {
	m.executorCapacity.WithLabelValues("used").Set(float64(used))
	m.executorCapacity.WithLabelValues("total").Set(float64(total))
}

func (m *Manager) UpdateSchedulerStats(stats map[string]interface{}) {
	if totalJobs, ok := stats["total_jobs"].(int); ok {
		m.schedulerStats.WithLabelValues("total_jobs").Set(float64(totalJobs))
	}
	if activeJobs, ok := stats["active_jobs"].(int); ok {
		m.schedulerStats.WithLabelValues("active_jobs").Set(float64(activeJobs))
	}
}

func (m *Manager) RecordError(collection, errorType string) {
	m.errorsTotal.WithLabelValues(collection, errorType).Inc()
}

func (m *Manager) GetRegistry() *prometheus.Registry {
	return prometheus.DefaultRegisterer.(*prometheus.Registry)
}