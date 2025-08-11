# Yggdrasil - Continuous API Testing Server

**The Problem**: Integration tests are development killers. They slow down local development cycles, bloat CI/CD pipelines, and interrupt deep work with flaky, time-consuming test runs. Traditional approaches force developers to wait for integration tests during development or consume precious pipeline resources in test environments.

**Our Solution**: Yggdrasil runs integration tests continuously in the background, completely separate from development and deployment workflows. By exposing test results as Prometheus metrics, teams can monitor API health, create alerts for regressions, and visualize trends without sacrificing development velocity or pipeline efficiency.

High-performance Go server that executes test suites (starting with Postman collections) on configurable schedules, freeing developers from integration testing overhead while maintaining comprehensive API monitoring through metrics-driven observability.

## Features

- 🔄 **Continuous Testing**: Cron-scheduled Postman collection execution
- 📊 **Prometheus Metrics**: Built-in metrics for Grafana dashboards  
- 🚀 **High Performance**: Go-based for low latency and memory usage
- 🔌 **Plugin Architecture**: Extensible beyond Newman/Postman
- ⚙️ **Hot Configuration**: Live config updates without restart
- 🌐 **REST API**: Health, stats, and admin endpoints

## Quick Start

**Prerequisites:** Go 1.20+, Newman CLI (`npm install -g newman`)

```bash
git clone https://github.com/bayking/yggdrasil.git
cd yggdrasil
go build ./cmd/yggdrasil
```

**Create a config file:**
```bash
cp configs/config.example.yaml configs/config.yaml
# Edit configs/config.yaml with your collections
```

**Run:**
```bash
./yggdrasil
# Server starts on port 9090
# Press Ctrl+C to stop, or curl -X POST localhost:9090/admin/shutdown
```

**Monitor:**
- Health: `curl http://localhost:9090/health`
- Metrics: `curl http://localhost:9090/metrics` 
- Jobs: `curl http://localhost:9090/scheduler/jobs`

## Configuration

**Environment Variables:**
- `YGGDRASIL_PORT` - Server port (default: 9090)
- `YGGDRASIL_CONFIG_FILE` - Config file path (default: `./configs/config.yaml`)

**Config File (`configs/config.yaml`):**
```yaml
server:
  port: 9090
  
global:
  collections_dir: "./collections"
  max_concurrent: 10
  environment:
    BASE_URL: "http://localhost:9090"

collections:
  - id: "api-tests"
    name: "API Tests"
    type: "newman"
    schedule: "*/5 * * * *"  # Every 5 minutes
    enabled: true
    source:
      type: "file"
      path: "./collections/api-tests.postman_collection.json"
```

**API Endpoints:**
- `GET /health` - Service health and stats
- `GET /metrics` - Prometheus metrics
- `GET /scheduler/jobs` - Scheduled job status
- `GET /executor/stats` - Execution statistics
- `POST /admin/shutdown` - Graceful shutdown

## Metrics

**Key Prometheus Metrics:**
- `yggdrasil_tests_total{collection, status}` - Test execution counts
- `yggdrasil_test_duration_seconds{collection}` - Test execution time
- `yggdrasil_newman_assertions_total{collection, result}` - Assertion results
- `yggdrasil_executor_capacity{type}` - System capacity (used/total)

## Scheduling

Cron syntax with seconds: `"*/30 * * * * *"` (every 30 seconds), `"0 */5 * * * *"` (every 5 minutes)

## License

MIT License