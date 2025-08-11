# Importing Your Existing Postman Collections

This guide shows how to use your existing Postman collections with Yggdrasil for continuous testing.

## Quick Import Workflow

### Step 1: Export from Postman
1. Open Postman and navigate to your collection
2. Click the "..." menu next to your collection name
3. Select "Export"
4. Choose "Collection v2.1 (recommended)" format
5. Save to your `collections/` directory

### Step 2: Export Environment (if using variables)
1. Click "Manage Environments" (gear icon in top right)
2. Select your environment
3. Click "Export" 
4. Save to your `configs/` directory

### Step 3: Configure Yggdrasil
Add your collection to `configs/yggdrasil.yaml`:

```yaml
collections:
  - id: "my-existing-api-tests"
    name: "My Existing API Tests"
    type: "newman"
    schedule: "0 */10 * * * *"  # Every 10 minutes
    source:
      type: "file"
      path: "./collections/My-API-Collection.postman_collection.json"
    config:
      environment_file: "./configs/My-Environment.postman_environment.json"
      timeout: "60s"
      iterations: 1
```

## Real-World Examples

### Example 1: E-commerce API Collection
Your existing collection might test:
- User authentication
- Product catalog APIs
- Shopping cart operations
- Order processing
- Payment integration

**Yggdrasil Configuration:**
```yaml
collections:
  - id: "ecommerce-api"
    name: "E-commerce API Tests"
    type: "newman"
    schedule: "0 */15 * * * *"  # Every 15 minutes
    source:
      type: "file" 
      path: "./collections/ecommerce-api.postman_collection.json"
    config:
      environment_file: "./configs/production.postman_environment.json"
      timeout: "2m"
      bail: false  # Continue even if individual tests fail
```

### Example 2: Microservices Health Checks
For distributed systems, you might have collections for:
- Service discovery
- Health endpoints
- Inter-service communication
- Database connectivity

**Yggdrasil Configuration:**
```yaml
collections:
  - id: "microservices-health"
    name: "Microservices Health Checks"
    type: "newman"
    schedule: "0 * * * * *"  # Every minute for health checks
    source:
      type: "file"
      path: "./collections/microservices-health.postman_collection.json"
    config:
      timeout: "10s"
      bail: true  # Fast failure for health checks
```

### Example 3: Using Postman API Integration
For teams using Postman's cloud workspace:

```yaml
collections:
  - id: "cloud-collection"
    name: "Cloud-based Collection"
    type: "newman"
    schedule: "0 0 */6 * * *"  # Every 6 hours
    source:
      type: "url"
      url: "https://api.getpostman.com/collections/YOUR_COLLECTION_ID"
      headers:
        X-API-Key: "{{POSTMAN_API_KEY}}"  # Set in environment
```

## Environment Variable Mapping

Your Postman environments map directly to Yggdrasil:

**Postman Environment:**
```json
{
  "values": [
    {"key": "base_url", "value": "https://api.example.com"},
    {"key": "api_key", "value": "your-secret-key"},
    {"key": "timeout", "value": "5000"}
  ]
}
```

**Yggdrasil Environment Override:**
```yaml
collections:
  - id: "my-tests"
    config:
      environment:
        base_url: "https://staging.api.example.com"  # Override for Yggdrasil
        timeout: "10000"
```

## Advanced Use Cases

### Collection with Pre/Post Scripts
Your existing collections with complex scripts work as-is:

```javascript
// Pre-request Script (runs in Newman)
const timestamp = Date.now();
pm.environment.set("request_timestamp", timestamp);

// Generate auth header
const apiKey = pm.environment.get("api_key");
pm.request.headers.add({
    key: "Authorization",
    value: `Bearer ${apiKey}`
});

// Test Script (runs in Newman)
pm.test("Response time is acceptable", function () {
    pm.expect(pm.response.responseTime).to.be.below(2000);
});

pm.test("API returns valid data", function () {
    const responseJson = pm.response.json();
    pm.expect(responseJson).to.have.property('data');
    pm.expect(responseJson.data).to.be.an('array');
});
```

### Multiple Environment Strategy
Run the same collection against different environments:

```yaml
collections:
  - id: "api-tests-staging"
    name: "API Tests - Staging"
    type: "newman"
    schedule: "0 */5 * * * *"  # Every 5 minutes
    source:
      type: "file"
      path: "./collections/api-tests.postman_collection.json"
    config:
      environment_file: "./configs/staging.postman_environment.json"
      
  - id: "api-tests-production"
    name: "API Tests - Production"
    type: "newman" 
    schedule: "0 */30 * * * *"  # Every 30 minutes (less frequent)
    source:
      type: "file"
      path: "./collections/api-tests.postman_collection.json"
    config:
      environment_file: "./configs/production.postman_environment.json"
```

## Migration Checklist

- [ ] Export collections from Postman (v2.1 format)
- [ ] Export environments from Postman
- [ ] Place files in appropriate directories
- [ ] Update file paths in configuration
- [ ] Test with `newman run` locally first
- [ ] Configure appropriate schedules for each collection
- [ ] Set up monitoring dashboards for new metrics
- [ ] Update team documentation

## Troubleshooting Common Issues

**Collection not running:**
- Check file paths are correct
- Verify Newman can run the collection locally: `newman run ./collections/your-collection.json`

**Environment variables not working:**
- Ensure environment file path is correct
- Check that variable names match between collection and environment
- Use Yggdrasil's environment override for sensitive values

**Tests failing in Yggdrasil but pass in Postman:**
- Check network connectivity from Yggdrasil server
- Verify environment differences (URLs, credentials)
- Review timeout settings

**Performance issues:**
- Adjust `iterations` and `delay_request` settings
- Consider splitting large collections into smaller, focused ones
- Review scheduling frequency