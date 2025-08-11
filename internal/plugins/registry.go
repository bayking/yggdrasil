package plugins

import (
	"fmt"
	"sync"

	"github.com/bayking/yggdrasil/internal/plugins/newman"
	"github.com/bayking/yggdrasil/pkg/testrunner"
)

type Registry struct {
	runners map[string]testrunner.TestRunner
	mu      sync.RWMutex
}

func NewRegistry() *Registry {
	registry := &Registry{
		runners: make(map[string]testrunner.TestRunner),
	}

	registry.RegisterDefaults()
	return registry
}

func (r *Registry) RegisterDefaults() {
	r.Register("newman", newman.New())
}

func (r *Registry) Register(name string, runner testrunner.TestRunner) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.runners[name]; exists {
		return fmt.Errorf("runner with name '%s' is already registered", name)
	}

	r.runners[name] = runner
	return nil
}

func (r *Registry) Get(name string) (testrunner.TestRunner, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	runner, exists := r.runners[name]
	if !exists {
		return nil, fmt.Errorf("no runner found with name '%s'", name)
	}

	return runner, nil
}

func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var names []string
	for name := range r.runners {
		names = append(names, name)
	}
	return names
}

func (r *Registry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.runners[name]; !exists {
		return fmt.Errorf("no runner found with name '%s'", name)
	}

	delete(r.runners, name)
	return nil
}

func (r *Registry) ValidateConfig(config testrunner.TestConfig) error {
	runner, err := r.Get(config.Type)
	if err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	return runner.Validate(config)
}