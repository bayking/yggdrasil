# Yggdrasil Examples

This directory contains example configurations and collections to help you get started with Yggdrasil.

## Contents

### Using Your Own Collections
- `IMPORTING.md` - **Complete guide to importing your existing Postman collections**

### Sample Collections
- `collections/sample-api-tests.postman_collection.json` - Sample collection for reference

### Configurations
- `configs/yggdrasil.example.yaml` - Main configuration file with real-world examples
- `configs/sample-environment.json` - Postman environment variables example
- `.env.example` - Environment variables for Docker/local development

### Docker Setup
- `docker-compose.example.yml` - Complete monitoring stack with Prometheus and Grafana
- `prometheus.yml` - Prometheus configuration for scraping Yggdrasil metrics
- `grafana/` - Grafana datasources and dashboard configuration

## Quick Start

1. **Copy configuration files:**
   ```bash
   cp examples/configs/yggdrasil.example.yaml configs/yggdrasil.yaml
   cp examples/.env.example .env
   ```

2. **Run with Docker Compose:**
   ```bash
   cp examples/docker-compose.example.yml docker-compose.yml
   docker-compose up -d
   ```

3. **Access services:**
   - Yggdrasil API: http://localhost:9090
   - Prometheus: http://localhost:9091
   - Grafana: http://localhost:3000 (admin/admin)

## Configuration Examples

### Basic Collection Configuration
```yaml
collections:
  - id: "my-api-tests"
    name: "My API Tests"
    type: "newman"
    schedule: "0 */5 * * * *"  # Every 5 minutes
    source:
      type: "file"
      path: "./collections/my-collection.json"
    config:
      timeout: "30s"
      iterations: 1
```

### URL-based Collection
```yaml
collections:
  - id: "remote-tests"
    name: "Remote Tests"
    type: "newman"
    schedule: "0 0 */2 * * *"  # Every 2 hours
    source:
      type: "url"
      url: "https://api.example.com/collection.json"
```

### Environment Variables
Use environment variables to override configuration:
```bash
YGGDRASIL_PORT=9000 ./yggdrasil
```

## Monitoring

The example docker-compose includes:
- **Prometheus** for metrics collection
- **Grafana** for visualization
- Pre-configured dashboards for Yggdrasil metrics

Key metrics exposed:
- `yggdrasil_tests_total{collection, status}` - Test execution counts
- `yggdrasil_test_duration_seconds{collection}` - Test execution time
- `yggdrasil_collections_active` - Active collections count
- `yggdrasil_errors_total{collection, type}` - Error counts

## Testing the Examples

1. Start Yggdrasil with the example configuration
2. The sample collection will run against JSONPlaceholder API
3. Check metrics at http://localhost:9090/metrics
4. View results in Grafana dashboards