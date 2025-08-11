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

**Use example configuration:**
```bash
cp examples/configs/yggdrasil.example.yaml configs/config.yaml
cp examples/.env.example .env
# Edit configs/config.yaml to add your collections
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

**Example with Docker:**
```bash
cp examples/docker-compose.example.yml docker-compose.yml
docker-compose up -d
# Access Grafana at http://localhost:3000 (admin/admin)
```

## Collections - Use Your Existing Postman Tests

**Yggdrasil works with your existing Postman collections** - no need to rewrite tests or learn new syntax. Simply point Yggdrasil at your `.postman_collection.json` files and configure schedules.

### Why This Matters for Adoption
- **Zero Migration Cost**: Use your existing Postman collections as-is
- **Familiar Testing**: Keep using Postman's test scripts, variables, and assertions
- **Team Productivity**: Developers already know how to write and maintain Postman tests
- **Incremental Adoption**: Start with one collection, add more over time

### How to Import Your Collections

**Option 1: Export from Postman App**
1. Open your collection in Postman
2. Click "..." → "Export" 
3. Choose "Collection v2.1" format
4. Save to your `collections/` directory
5. Reference in Yggdrasil config

**Option 2: Use Postman API**
```bash
# Get your collections via Postman API
curl -X GET https://api.getpostman.com/collections \
  -H "X-API-Key: YOUR_POSTMAN_API_KEY"

# Download specific collection
curl -X GET https://api.getpostman.com/collections/COLLECTION_ID \
  -H "X-API-Key: YOUR_POSTMAN_API_KEY" \
  -o ./collections/my-api-tests.json
```

**Option 3: Direct URL Reference**
```yaml
collections:
  - id: "existing-tests"
    source:
      type: "url"
      url: "https://api.getpostman.com/collections/COLLECTION_ID"
      headers:
        X-API-Key: "YOUR_POSTMAN_API_KEY"
```

### Collection Sources
- **Local Files**: Your exported `.postman_collection.json` files
- **Postman API**: Direct integration with your Postman workspace
- **Remote URLs**: Collections hosted anywhere accessible via HTTP
- **Version Control**: Collections checked into your repo alongside code

## Configuration

**Environment Variables:**
- `YGGDRASIL_PORT` - Server port (default: 9090)
- `YGGDRASIL_CONFIG_FILE` - Config file path (default: `./configs/config.yaml`)

See [`examples/`](./examples/) directory for complete configuration examples including:
- Sample Postman collections with realistic API tests
- Full configuration files with multiple collection types
- Docker Compose setup with Prometheus and Grafana
- Environment variable templates

**Basic Config Structure:**
```yaml
server:
  port: 9090
  
global:
  collections_dir: "./collections"
  max_concurrent: 10

collections:
  - id: "api-health-checks"
    name: "API Health Checks" 
    type: "newman"
    schedule: "0 * * * * *"  # Every minute
    source:
      type: "file"
      path: "./collections/health-checks.postman_collection.json"
    config:
      timeout: "10s"
      
  - id: "integration-tests"
    name: "Full Integration Suite"
    type: "newman"  
    schedule: "0 0 */4 * * *"  # Every 4 hours
    source:
      type: "url"
      url: "https://api.example.com/collections/integration.json"
    config:
      environment_file: "./configs/production.postman_environment.json"
      timeout: "2m"
      iterations: 3
```

**API Endpoints:**

*Core Endpoints:*
- `GET /health` - Service health and stats
- `GET /metrics` - Prometheus metrics
- `POST /admin/shutdown` - Graceful shutdown

*Collection Management:*
- `GET /collections` - List all collections
- `POST /collections` - Upload new collection file
- `GET /collections/{id}` - Get collection details
- `PUT /collections/{id}` - Update collection configuration
- `DELETE /collections/{id}` - Remove collection
- `POST /collections/{id}/run` - Run collection immediately

*Monitoring:*
- `GET /scheduler/jobs` - Scheduled job status
- `GET /executor/stats` - Execution statistics
- `GET /collections/{id}/results` - Latest test results
- `GET /collections/{id}/history` - Test execution history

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