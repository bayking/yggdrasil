package testrunner

import (
	"context"
	"time"
)

type TestRunner interface {
	Name() string
	Execute(ctx context.Context, config TestConfig) (*TestResult, error)
	Validate(config TestConfig) error
}

type TestConfig struct {
	ID           string            `yaml:"id" json:"id"`
	Name         string            `yaml:"name" json:"name"`
	Type         string            `yaml:"type" json:"type"`
	Source       SourceConfig      `yaml:"source" json:"source"`
	Environment  map[string]string `yaml:"environment,omitempty" json:"environment,omitempty"`
	Variables    map[string]string `yaml:"variables,omitempty" json:"variables,omitempty"`
	Timeout      time.Duration     `yaml:"timeout,omitempty" json:"timeout,omitempty"`
	Retries      int               `yaml:"retries,omitempty" json:"retries,omitempty"`
	ExtraOptions map[string]any    `yaml:"extra_options,omitempty" json:"extra_options,omitempty"`
}

type SourceConfig struct {
	Type string `yaml:"type" json:"type"`
	Path string `yaml:"path,omitempty" json:"path,omitempty"`
	URL  string `yaml:"url,omitempty" json:"url,omitempty"`
	Data string `yaml:"data,omitempty" json:"data,omitempty"`
}

type TestResult struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Status    TestStatus        `json:"status"`
	StartTime time.Time         `json:"start_time"`
	EndTime   time.Time         `json:"end_time"`
	Duration  time.Duration     `json:"duration"`
	Summary   TestSummary       `json:"summary"`
	Details   map[string]any    `json:"details,omitempty"`
	Error     string            `json:"error,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

type TestStatus string

const (
	StatusPending  TestStatus = "pending"
	StatusRunning  TestStatus = "running"
	StatusPassed   TestStatus = "passed"
	StatusFailed   TestStatus = "failed"
	StatusError    TestStatus = "error"
	StatusSkipped  TestStatus = "skipped"
	StatusTimeout  TestStatus = "timeout"
)

type TestSummary struct {
	Total   int `json:"total"`
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
}

type Collection struct {
	ID       string         `yaml:"id" json:"id"`
	Name     string         `yaml:"name" json:"name"`
	Type     string         `yaml:"type" json:"type"`
	Schedule string         `yaml:"schedule" json:"schedule"`
	Source   SourceConfig   `yaml:"source" json:"source"`
	Config   TestConfig     `yaml:"config" json:"config"`
	Enabled  bool           `yaml:"enabled" json:"enabled"`
	Tags     []string       `yaml:"tags,omitempty" json:"tags,omitempty"`
}

type Config struct {
	Server      ServerConfig  `yaml:"server" json:"server"`
	Collections []Collection  `yaml:"collections" json:"collections"`
	Global      GlobalConfig  `yaml:"global" json:"global"`
}

type ServerConfig struct {
	Port        int    `yaml:"port" json:"port"`
	Host        string `yaml:"host" json:"host"`
	LogLevel    string `yaml:"log_level" json:"log_level"`
	MetricsPath string `yaml:"metrics_path" json:"metrics_path"`
}

type GlobalConfig struct {
	CollectionsDir string            `yaml:"collections_dir" json:"collections_dir"`
	DefaultTimeout time.Duration     `yaml:"default_timeout" json:"default_timeout"`
	MaxConcurrent  int               `yaml:"max_concurrent" json:"max_concurrent"`
	Environment    map[string]string `yaml:"environment,omitempty" json:"environment,omitempty"`
}