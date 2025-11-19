# Insider Assessment Project
## Makefile Commands
`make setup` Cleans and organizes Go module dependencies and builds the services defined in the docker compose file.

`make up` Starts postgres service in the background.

`make down` Stops and removes the containers and related resources created by docker compose.

`make run` Runs the Go application directly.
## Requests

### Example Event Request

```sh
curl --location 'localhost:3000/events' \
--header 'Content-Type: application/json' \
--data '{
    "event_name": "product_view",
    "channel": "web",
    "campaign_id": "cmp_987",
    "user_id": "user_123",
    "timestamp": 1723475612,
    "tags": [
        "electronics",
        "homepage",
        "flash_sale"
    ],
    "metadata": {
        "product_id": "prod-789",
        "price": 129.99,
        "currency": "TRY",
        "referrer": "google"
    }
}'
```

### Example Metrics Request

```sh
curl --location 'localhost:3000/metrics?event_name=product_view&from=1700000000&to=2000000000'
```
*event_name, from, to is mandatory.*

## TODO's
#### Configuration service
#### API Documentation (Swagger / OpenAPI)
#### Bulk Event Endpoint
#### Rate Limiter
#### Integration & Unit Tests
#### Load Test

## Tradeoffs
### PostgreSQL vs. ClickHouse
PostgreSQL provides transactional guarantees and flexibility, but for high-volume analytical workloads, ClickHouse would deliver significantly faster aggregation and lower storage costs.

### GORM vs. Native pgx
GORM speeds up development and improves readability, but it introduces additional overhead. A native pgx implementation could reduce latency and increase throughput under heavy write loads.

### No Caching Layer
Metrics endpoints always hit the database. Introducing a Redis caching layer would reduce both latency and PostgreSQL load for frequently accessed metrics.