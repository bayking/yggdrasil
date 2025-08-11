package scheduler

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/bayking/yggdrasil/pkg/testrunner"
)

type ExecutionCallback func(ctx context.Context, collection testrunner.Collection) error

type Scheduler struct {
	cron     *cron.Cron
	jobs     map[string]cron.EntryID
	callback ExecutionCallback
	mu       sync.RWMutex
	ctx      context.Context
	cancel   context.CancelFunc
}

type JobInfo struct {
	CollectionID string    `json:"collection_id"`
	Schedule     string    `json:"schedule"`
	NextRun      time.Time `json:"next_run"`
	LastRun      time.Time `json:"last_run,omitempty"`
	Status       string    `json:"status"`
}

func New(callback ExecutionCallback) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &Scheduler{
		cron:     cron.New(cron.WithSeconds()),
		jobs:     make(map[string]cron.EntryID),
		callback: callback,
		ctx:      ctx,
		cancel:   cancel,
	}
}

func (s *Scheduler) Start() error {
	s.cron.Start()
	log.Println("Scheduler started")
	return nil
}

func (s *Scheduler) Stop() {
	s.cancel()
	cronCtx := s.cron.Stop()
	select {
	case <-cronCtx.Done():
		log.Println("Scheduler stopped gracefully")
	case <-time.After(10 * time.Second):
		log.Println("Scheduler stop timeout, forcing shutdown")
	}
}

func (s *Scheduler) AddCollection(collection testrunner.Collection) error {
	if !collection.Enabled {
		return nil
	}

	if collection.Schedule == "" {
		return fmt.Errorf("collection %s has no schedule defined", collection.ID)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if existingJobID, exists := s.jobs[collection.ID]; exists {
		s.cron.Remove(existingJobID)
		log.Printf("Removed existing job for collection: %s", collection.ID)
	}

	job := s.createCollectionJob(collection)
	entryID, err := s.cron.AddFunc(collection.Schedule, job)
	if err != nil {
		return fmt.Errorf("failed to schedule collection %s: %w", collection.ID, err)
	}

	s.jobs[collection.ID] = entryID
	log.Printf("Scheduled collection '%s' with cron: %s", collection.ID, collection.Schedule)

	return nil
}

func (s *Scheduler) RemoveCollection(collectionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if jobID, exists := s.jobs[collectionID]; exists {
		s.cron.Remove(jobID)
		delete(s.jobs, collectionID)
		log.Printf("Removed scheduled job for collection: %s", collectionID)
		return nil
	}

	return fmt.Errorf("no scheduled job found for collection: %s", collectionID)
}

func (s *Scheduler) UpdateCollection(collection testrunner.Collection) error {
	if err := s.RemoveCollection(collection.ID); err != nil {
		log.Printf("Warning: failed to remove existing job for collection %s: %v", collection.ID, err)
	}
	
	return s.AddCollection(collection)
}

func (s *Scheduler) GetJobInfo(collectionID string) (*JobInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	jobID, exists := s.jobs[collectionID]
	if !exists {
		return nil, fmt.Errorf("no job found for collection: %s", collectionID)
	}

	entry := s.cron.Entry(jobID)
	if entry.ID == 0 {
		return nil, fmt.Errorf("job entry not found for collection: %s", collectionID)
	}

	return &JobInfo{
		CollectionID: collectionID,
		NextRun:      entry.Next,
		Status:       "scheduled",
	}, nil
}

func (s *Scheduler) ListJobs() map[string]*JobInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	jobs := make(map[string]*JobInfo)
	for collectionID, jobID := range s.jobs {
		entry := s.cron.Entry(jobID)
		if entry.ID != 0 {
			jobs[collectionID] = &JobInfo{
				CollectionID: collectionID,
				NextRun:      entry.Next,
				Status:       "scheduled",
			}
		}
	}

	return jobs
}

func (s *Scheduler) TriggerNow(collectionID string, collection testrunner.Collection) {
	go func() {
		log.Printf("Manually triggering collection: %s", collectionID)
		if err := s.callback(s.ctx, collection); err != nil {
			log.Printf("Manual execution of collection %s failed: %v", collectionID, err)
		}
	}()
}

func (s *Scheduler) createCollectionJob(collection testrunner.Collection) func() {
	return func() {
		select {
		case <-s.ctx.Done():
			return
		default:
		}

		log.Printf("Executing scheduled collection: %s", collection.ID)
		
		jobCtx := s.ctx
		if collection.Config.Timeout > 0 {
			var cancel context.CancelFunc
			jobCtx, cancel = context.WithTimeout(s.ctx, collection.Config.Timeout)
			defer cancel()
		}

		if err := s.callback(jobCtx, collection); err != nil {
			log.Printf("Scheduled execution of collection %s failed: %v", collection.ID, err)
		} else {
			log.Printf("Scheduled execution of collection %s completed successfully", collection.ID)
		}
	}
}

func (s *Scheduler) GetStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entries := s.cron.Entries()
	
	stats := map[string]interface{}{
		"total_jobs":    len(s.jobs),
		"active_jobs":   len(entries),
		"scheduler_running": len(entries) > 0,
	}

	if len(entries) > 0 {
		var nextExecution time.Time
		for _, entry := range entries {
			if nextExecution.IsZero() || entry.Next.Before(nextExecution) {
				nextExecution = entry.Next
			}
		}
		stats["next_execution"] = nextExecution
	}

	return stats
}