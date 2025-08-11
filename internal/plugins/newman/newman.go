package newman

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/bayking/yggdrasil/pkg/testrunner"
)

type NewmanRunner struct{}

type NewmanReport struct {
	Collection struct {
		Info struct {
			Name string `json:"name"`
		} `json:"info"`
	} `json:"collection"`
	Run struct {
		Stats struct {
			Iterations struct {
				Total int `json:"total"`
			} `json:"iterations"`
			Items struct {
				Total int `json:"total"`
			} `json:"items"`
			Scripts struct {
				Total int `json:"total"`
			} `json:"scripts"`
			Prerequests struct {
				Total int `json:"total"`
			} `json:"prerequests"`
			Requests struct {
				Total int `json:"total"`
			} `json:"requests"`
			Tests struct {
				Total int `json:"total"`
			} `json:"tests"`
			Assertions struct {
				Total  int `json:"total"`
				Failed int `json:"failed"`
			} `json:"assertions"`
			TestScripts struct {
				Total  int `json:"total"`
				Failed int `json:"failed"`
			} `json:"testScripts"`
		} `json:"stats"`
		Failures []struct {
			Error struct {
				Name    string `json:"name"`
				Message string `json:"message"`
				Test    string `json:"test"`
			} `json:"error"`
			At string `json:"at"`
		} `json:"failures"`
		Executions []struct {
			Item struct {
				Name string `json:"name"`
			} `json:"item"`
			Request struct {
				Method string `json:"method"`
				URL    struct {
					Raw string `json:"raw"`
				} `json:"url"`
			} `json:"request"`
			Response struct {
				Code   int    `json:"code"`
				Status string `json:"status"`
				Time   int    `json:"responseTime"`
			} `json:"response"`
			Assertions []struct {
				Assertion string `json:"assertion"`
				Error     *struct {
					Name    string `json:"name"`
					Index   int    `json:"index"`
					Test    string `json:"test"`
					Message string `json:"message"`
				} `json:"error,omitempty"`
			} `json:"assertions"`
		} `json:"executions"`
	} `json:"run"`
	Timings struct {
		ResponseAverage float64 `json:"responseAverage"`
		ResponseMin     int     `json:"responseMin"`
		ResponseMax     int     `json:"responseMax"`
		ResponseTotal   int     `json:"responseTotal"`
		DnsAverage      float64 `json:"dnsAverage"`
		DnsMin          int     `json:"dnsMin"`
		DnsMax          int     `json:"dnsMax"`
		DnsTotal        int     `json:"dnsTotal"`
		FirstByteAverage float64 `json:"firstByteAverage"`
		FirstByteMin     int     `json:"firstByteMin"`
		FirstByteMax     int     `json:"firstByteMax"`
		FirstByteTotal   int     `json:"firstByteTotal"`
	} `json:"timings"`
}

func New() *NewmanRunner {
	return &NewmanRunner{}
}

func (n *NewmanRunner) Name() string {
	return "newman"
}

func (n *NewmanRunner) Validate(config testrunner.TestConfig) error {
	if config.Type != "newman" {
		return fmt.Errorf("invalid test type: %s, expected: newman", config.Type)
	}

	if config.Source.Type == "" {
		return fmt.Errorf("source type is required")
	}

	switch config.Source.Type {
	case "file":
		if config.Source.Path == "" {
			return fmt.Errorf("source path is required for file type")
		}
		if _, err := os.Stat(config.Source.Path); err != nil {
			return fmt.Errorf("source file not found: %s", config.Source.Path)
		}
	case "url":
		if config.Source.URL == "" {
			return fmt.Errorf("source URL is required for url type")
		}
	case "data":
		if config.Source.Data == "" {
			return fmt.Errorf("source data is required for data type")
		}
	default:
		return fmt.Errorf("unsupported source type: %s", config.Source.Type)
	}

	if _, err := exec.LookPath("newman"); err != nil {
		return fmt.Errorf("newman CLI not found in PATH: %w", err)
	}

	return nil
}

func (n *NewmanRunner) Execute(ctx context.Context, config testrunner.TestConfig) (*testrunner.TestResult, error) {
	result := &testrunner.TestResult{
		ID:        config.ID,
		Name:      config.Name,
		Status:    testrunner.StatusRunning,
		StartTime: time.Now(),
		Metadata:  make(map[string]string),
		Details:   make(map[string]any),
	}

	defer func() {
		result.EndTime = time.Now()
		result.Duration = result.EndTime.Sub(result.StartTime)
	}()

	if err := n.Validate(config); err != nil {
		result.Status = testrunner.StatusError
		result.Error = err.Error()
		return result, err
	}

	tempDir, err := os.MkdirTemp("", "yggdrasil-newman-")
	if err != nil {
		result.Status = testrunner.StatusError
		result.Error = fmt.Sprintf("failed to create temp directory: %v", err)
		return result, err
	}
	defer os.RemoveAll(tempDir)

	collectionPath, err := n.prepareCollection(config, tempDir)
	if err != nil {
		result.Status = testrunner.StatusError
		result.Error = err.Error()
		return result, err
	}

	reportPath := filepath.Join(tempDir, "newman-report.json")

	args := []string{
		"run", collectionPath,
		"--reporters", "json",
		"--reporter-json-export", reportPath,
	}

	if config.Timeout > 0 {
		args = append(args, "--timeout", fmt.Sprintf("%d", config.Timeout.Milliseconds()))
	}

	for key, value := range config.Environment {
		args = append(args, "--env-var", fmt.Sprintf("%s=%s", key, value))
	}

	for key, value := range config.Variables {
		args = append(args, "--global-var", fmt.Sprintf("%s=%s", key, value))
	}

	if bail, ok := config.ExtraOptions["bail"].(bool); ok && bail {
		args = append(args, "--bail")
	}

	if verbose, ok := config.ExtraOptions["verbose"].(bool); ok && verbose {
		args = append(args, "--verbose")
	}

	if insecure, ok := config.ExtraOptions["insecure"].(bool); ok && insecure {
		args = append(args, "--insecure")
	}

	cmd := exec.CommandContext(ctx, "newman", args...)
	
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	cmdErr := cmd.Run()
	if cmdErr != nil && ctx.Err() == context.DeadlineExceeded {
		result.Status = testrunner.StatusTimeout
		result.Error = "test execution timed out"
		return result, nil
	}

	report, err := n.parseReport(reportPath)
	if err != nil {
		if cmdErr != nil {
			result.Status = testrunner.StatusError
			result.Error = fmt.Sprintf("newman execution failed: %v\nstderr: %s\nreport parse error: %v", cmdErr, stderr.String(), err)
			return result, nil
		}
		result.Status = testrunner.StatusError
		result.Error = fmt.Sprintf("failed to parse newman report: %v", err)
		return result, err
	}

	n.populateResult(result, report)

	if cmdErr != nil && result.Status == testrunner.StatusPassed {
		result.Status = testrunner.StatusFailed
		result.Error = fmt.Sprintf("newman command failed but tests passed: %v\nstderr: %s", cmdErr, stderr.String())
	}

	return result, nil
}

func (n *NewmanRunner) prepareCollection(config testrunner.TestConfig, tempDir string) (string, error) {
	switch config.Source.Type {
	case "file":
		return config.Source.Path, nil
	
	case "url":
		return "", fmt.Errorf("URL source type not yet implemented")
	
	case "data":
		collectionPath := filepath.Join(tempDir, "collection.json")
		if err := os.WriteFile(collectionPath, []byte(config.Source.Data), 0644); err != nil {
			return "", fmt.Errorf("failed to write collection data: %w", err)
		}
		return collectionPath, nil
	
	default:
		return "", fmt.Errorf("unsupported source type: %s", config.Source.Type)
	}
}

func (n *NewmanRunner) parseReport(reportPath string) (*NewmanReport, error) {
	data, err := os.ReadFile(reportPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read report file: %w", err)
	}

	var report NewmanReport
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, fmt.Errorf("failed to parse report JSON: %w", err)
	}

	return &report, nil
}

func (n *NewmanRunner) populateResult(result *testrunner.TestResult, report *NewmanReport) {
	stats := report.Run.Stats

	result.Summary = testrunner.TestSummary{
		Total:   stats.Assertions.Total,
		Passed:  stats.Assertions.Total - stats.Assertions.Failed,
		Failed:  stats.Assertions.Failed,
		Skipped: 0,
	}

	if stats.Assertions.Failed > 0 {
		result.Status = testrunner.StatusFailed
	} else {
		result.Status = testrunner.StatusPassed
	}

	result.Details["collection_name"] = report.Collection.Info.Name
	result.Details["iterations"] = stats.Iterations.Total
	result.Details["requests"] = stats.Requests.Total
	result.Details["test_scripts"] = stats.TestScripts.Total
	result.Details["prerequest_scripts"] = stats.Prerequests.Total
	result.Details["failures"] = report.Run.Failures
	result.Details["timings"] = report.Timings

	result.Metadata["runner"] = "newman"
	result.Metadata["collection_name"] = report.Collection.Info.Name
	result.Metadata["requests_total"] = fmt.Sprintf("%d", stats.Requests.Total)
	result.Metadata["assertions_total"] = fmt.Sprintf("%d", stats.Assertions.Total)
	result.Metadata["assertions_failed"] = fmt.Sprintf("%d", stats.Assertions.Failed)

	if len(report.Run.Failures) > 0 {
		var failureMessages []string
		for _, failure := range report.Run.Failures {
			failureMessages = append(failureMessages, failure.Error.Message)
		}
		result.Error = fmt.Sprintf("Test failures: %v", failureMessages)
	}
}