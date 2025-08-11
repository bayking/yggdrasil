package executor

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/bayking/yggdrasil/internal/plugins"
	"github.com/bayking/yggdrasil/pkg/testrunner"
)

type MetricsCallback func(*testrunner.TestResult)

type Executor struct {
	registry        *plugins.Registry
	maxConcurrent   int
	semaphore       chan struct{}
	activeJobs      map[string]*ExecutionInfo
	jobsMutex       sync.RWMutex
	metricsCallback MetricsCallback
	globalEnv       map[string]string
}

type ExecutionInfo struct {
	CollectionID string                 `json:"collection_id"`
	Status       string                 `json:"status"`
	StartTime    time.Time              `json:"start_time"`
	EndTime      *time.Time             `json:"end_time,omitempty"`
	Duration     *time.Duration         `json:"duration,omitempty"`
	Result       *testrunner.TestResult `json:"result,omitempty"`
	Error        string                 `json:"error,omitempty"`
}

type ExecutionStats struct {
	TotalJobs     int                     `json:"total_jobs"`
	ActiveJobs    int                     `json:"active_jobs"`
	CompletedJobs int                     `json:"completed_jobs"`
	FailedJobs    int                     `json:"failed_jobs"`
	ActiveDetails map[string]*ExecutionInfo `json:"active_details"`
}

func New(registry *plugins.Registry, maxConcurrent int, metricsCallback MetricsCallback, globalEnv map[string]string) *Executor {
	return &Executor{
		registry:        registry,
		maxConcurrent:   maxConcurrent,
		semaphore:       make(chan struct{}, maxConcurrent),
		activeJobs:      make(map[string]*ExecutionInfo),
		metricsCallback: metricsCallback,
		globalEnv:       globalEnv,
	}
}

func (e *Executor) Execute(ctx context.Context, collection testrunner.Collection) error {
	select {
	case e.semaphore <- struct{}{}:
		defer func() { <-e.semaphore }()
	case <-ctx.Done():
		return fmt.Errorf("execution cancelled: %w", ctx.Err())
	}

	execInfo := &ExecutionInfo{
		CollectionID: collection.ID,
		Status:       "running",
		StartTime:    time.Now(),
	}

	e.setJobInfo(collection.ID, execInfo)
	defer e.removeJobInfo(collection.ID)

	log.Printf("Starting execution of collection: %s", collection.ID)

	runner, err := e.registry.Get(collection.Type)
	if err != nil {
		execInfo.Status = "error"
		execInfo.Error = fmt.Sprintf("failed to get runner: %v", err)
		return err
	}

	config := e.prepareTestConfig(collection)
	
	var result *testrunner.TestResult
	var lastErr error

	maxRetries := config.Retries
	if maxRetries == 0 {
		maxRetries = 1
	}

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			log.Printf("Retrying collection %s, attempt %d/%d", collection.ID, attempt+1, maxRetries)
			time.Sleep(time.Duration(attempt) * time.Second)
		}

		attemptCtx := ctx
		if config.Timeout > 0 {
			var cancel context.CancelFunc
			attemptCtx, cancel = context.WithTimeout(ctx, config.Timeout)
			defer cancel()
		}

		result, lastErr = runner.Execute(attemptCtx, config)
		
		if lastErr == nil && (result.Status == testrunner.StatusPassed || result.Status == testrunner.StatusSkipped) {
			break
		}

		if result != nil && result.Status == testrunner.StatusTimeout {
			break
		}
	}

	endTime := time.Now()
	duration := endTime.Sub(execInfo.StartTime)
	
	execInfo.EndTime = &endTime
	execInfo.Duration = &duration
	execInfo.Result = result

	if lastErr != nil {
		execInfo.Status = "error"
		execInfo.Error = lastErr.Error()
		log.Printf("Collection %s failed after %d attempts: %v", collection.ID, maxRetries, lastErr)
	} else {
		switch result.Status {
		case testrunner.StatusPassed:
			execInfo.Status = "passed"
			log.Printf("Collection %s completed successfully", collection.ID)
		case testrunner.StatusFailed:
			execInfo.Status = "failed"
			log.Printf("Collection %s failed with test failures", collection.ID)
		case testrunner.StatusTimeout:
			execInfo.Status = "timeout"
			log.Printf("Collection %s timed out", collection.ID)
		default:
			execInfo.Status = "error"
			log.Printf("Collection %s completed with status: %s", collection.ID, result.Status)
		}
	}

	if e.metricsCallback != nil && result != nil {
		e.metricsCallback(result)
	}

	return lastErr
}

func (e *Executor) prepareTestConfig(collection testrunner.Collection) testrunner.TestConfig {
	config := collection.Config
	config.ID = collection.ID
	config.Name = collection.Name
	config.Type = collection.Type
	config.Source = collection.Source

	if config.Timeout == 0 && collection.Config.Timeout > 0 {
		config.Timeout = collection.Config.Timeout
	}

	if config.Retries == 0 && collection.Config.Retries > 0 {
		config.Retries = collection.Config.Retries
	}

	if config.Environment == nil {
		config.Environment = make(map[string]string)
	}

	// Add global environment variables first
	for key, value := range e.globalEnv {
		config.Environment[key] = value
	}

	// Collection-specific environment variables override global ones
	for key, value := range collection.Config.Environment {
		config.Environment[key] = value
	}

	if config.Variables == nil {
		config.Variables = make(map[string]string)
	}

	for key, value := range collection.Config.Variables {
		config.Variables[key] = value
	}

	return config
}

func (e *Executor) setJobInfo(collectionID string, info *ExecutionInfo) {
	e.jobsMutex.Lock()
	defer e.jobsMutex.Unlock()
	e.activeJobs[collectionID] = info
}

func (e *Executor) removeJobInfo(collectionID string) {
	e.jobsMutex.Lock()
	defer e.jobsMutex.Unlock()
	delete(e.activeJobs, collectionID)
}

func (e *Executor) GetJobInfo(collectionID string) (*ExecutionInfo, bool) {
	e.jobsMutex.RLock()
	defer e.jobsMutex.RUnlock()
	info, exists := e.activeJobs[collectionID]
	return info, exists
}

func (e *Executor) GetStats() *ExecutionStats {
	e.jobsMutex.RLock()
	defer e.jobsMutex.RUnlock()

	activeDetails := make(map[string]*ExecutionInfo)
	for id, info := range e.activeJobs {
		activeDetails[id] = info
	}

	return &ExecutionStats{
		ActiveJobs:    len(e.activeJobs),
		ActiveDetails: activeDetails,
	}
}

func (e *Executor) GetCapacity() (used, total int) {
	return len(e.semaphore), e.maxConcurrent
}

func (e *Executor) IsRunning(collectionID string) bool {
	e.jobsMutex.RLock()
	defer e.jobsMutex.RUnlock()
	_, exists := e.activeJobs[collectionID]
	return exists
}