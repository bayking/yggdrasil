# Yggdrasil - Continuous API Testing Server

## Project Overview

**The Problem**: Integration tests are development killers. They slow down local development cycles, bloat CI/CD pipelines, and interrupt deep work with flaky, time-consuming test runs. Traditional approaches force developers to wait for integration tests during development or consume precious pipeline resources in test environments.

**Our Solution**: Yggdrasil runs integration tests continuously in the background, completely separate from development and deployment workflows. By exposing test results as Prometheus metrics, teams can monitor API health, create alerts for regressions, and visualize trends without sacrificing development velocity or pipeline efficiency.

A high-performance Go webserver that executes test suites (starting with Postman collections via Newman) on configurable schedules, freeing developers from integration testing overhead while maintaining comprehensive API monitoring through metrics-driven observability.

## Technology Stack
- **Language**: Go (chosen for high performance, low latency, low memory footprint)
- **Web Framework**: Gin
- **Metrics**: Prometheus client
- **Architecture**: Plugin-based system for test framework abstraction

## Requirements Summary
- Framework agnostic (starting with Postman/Newman)
- Multiple input methods: file upload, internet fetch, REST API
- Configurable scheduling: collection and test level
- Environment variables override config files
- Prometheus metrics endpoint
- Concurrent test execution
- Hot configuration reload
- Docker support
- In-memory results, file-based config
- Continue on errors, report as metrics

## Directory Structure
```
yggdrasil/
├── cmd/yggdrasil/          # Main application entry point
├── internal/
│   ├── config/             # Configuration management & hot reload
│   ├── scheduler/          # Test scheduling engine (cron-like)
│   ├── executor/           # Concurrent test execution with goroutines
│   ├── plugins/            # Test framework abstraction layer
│   │   └── newman/         # Newman plugin implementation
│   ├── metrics/            # Prometheus metrics collection
│   ├── api/                # REST API handlers
│   └── storage/            # File operations & management
├── pkg/testrunner/         # Public interfaces and types
├── configs/                # Default configuration files
├── collections/            # Test collections storage directory
├── Dockerfile              # Container configuration
├── docker-compose.yml      # Development environment
├── go.mod                  # Go module definition
└── go.sum                  # Go module checksums
```

## Implementation Roadmap

### Phase 1: Core Infrastructure
1. **Project Setup**
   - Initialize Go module: `go mod init github.com/mustafabay/yggdrasil`
   - Create directory structure
   - Set up basic dependencies

2. **Configuration Management** 
   - YAML/JSON config file support
   - Environment variable overrides
   - Hot reload with file watchers
   - Configuration hierarchy: Global → Collection → Test

3. **Plugin System**
   - Define TestRunner interface
   - Plugin registration mechanism
   - Base plugin structures

4. **Newman Plugin**
   - Implement Newman wrapper
   - Postman collection parsing
   - Environment and variable support

### Phase 2: Execution Engine
5. **Scheduler Engine**
   - Cron-like scheduling per collection
   - Configurable intervals
   - Immediate execution support

6. **Test Executor**
   - Concurrent execution with goroutines
   - Resource management
   - Error handling and recovery

7. **Metrics Collection**
   - Prometheus metrics setup
   - Test execution metrics (count, duration, success/failure rates)
   - System metrics (memory, CPU usage)
   - `/metrics` endpoint

### Phase 3: API and Management
8. **REST API Server**
   - Collection CRUD operations
   - Test management endpoints
   - Status and health endpoints
   - File upload/download endpoints

9. **File Management**
   - Local file upload/storage
   - URL fetching for remote collections
   - File validation and parsing

10. **Hot Reload System**
    - Configuration file watchers
    - Dynamic config updates
    - Runtime reconfiguration

### Phase 4: Deployment
11. **Docker Support**
    - Multi-stage Dockerfile
    - Minimal base image
    - docker-compose for development
    - Environment variable configuration

12. **Documentation**
    - API documentation
    - Configuration examples
    - Deployment guides

### Phase 5: Web GUI (Secondary Priority)
13. **Basic Web Interface**
    - Collection management
    - Test status dashboard
    - Configuration interface
    - Metrics visualization

## Key Interfaces and Types

### TestRunner Interface
```go
type TestRunner interface {
    Name() string
    Execute(ctx context.Context, config TestConfig) (*TestResult, error)
    Validate(config TestConfig) error
}
```

### Configuration Structure
```go
type Config struct {
    Server   ServerConfig     `yaml:"server"`
    Collections []Collection  `yaml:"collections"`
    Global   GlobalConfig     `yaml:"global"`
}

type Collection struct {
    ID       string           `yaml:"id"`
    Name     string           `yaml:"name"`
    Type     string           `yaml:"type"` // "newman", "playwright", etc.
    Schedule string           `yaml:"schedule"` // cron expression
    Source   SourceConfig     `yaml:"source"`
    Config   TestConfig       `yaml:"config"`
}
```

### Metrics to Expose
- `yggdrasil_tests_total{collection, status}` - Total test executions
- `yggdrasil_test_duration_seconds{collection}` - Test execution duration
- `yggdrasil_collections_active` - Number of active collections
- `yggdrasil_scheduler_jobs_queued` - Queued jobs count
- `yggdrasil_errors_total{collection, type}` - Error counts by type

## Dependencies
```go
// Core dependencies
github.com/gin-gonic/gin           // Web framework
github.com/prometheus/client_golang // Metrics
github.com/robfig/cron/v3          // Scheduling
github.com/fsnotify/fsnotify       // File watching
gopkg.in/yaml.v3                   // Configuration parsing

// Newman execution
os/exec for Newman CLI integration
```

## Environment Variables
- `YGGDRASIL_CONFIG_FILE` - Configuration file path
- `YGGDRASIL_PORT` - Server port (default: 8080)
- `YGGDRASIL_LOG_LEVEL` - Logging level
- `YGGDRASIL_COLLECTIONS_DIR` - Collections storage directory
- `YGGDRASIL_METRICS_PATH` - Metrics endpoint path (default: /metrics)

## Current Status
- Project structure planned
- Technology stack selected
- Requirements documented
- Ready to begin implementation

## Next Steps
1. Set up Go module and project structure
2. Implement configuration management
3. Build plugin system foundation
4. Create Newman plugin
5. Develop scheduler and executor

## Notes
- Focus on performance and low resource usage
- Error resilience - continue on failures
- Plugin architecture for future extensibility
- Hot reload for operational flexibility
- Container-first deployment strategy