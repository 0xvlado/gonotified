# GoNotified - Lean FCM Notification Microservice

A focused Go microservice that consumes messages from RabbitMQ, stores them in MongoDB, and sends push notifications via Firebase Cloud Messaging (FCM) with proper error handling and dead letter exchange (DLX) support.

## Architecture

```
RabbitMQ → Go Service → MongoDB
              ↓
           FCM (Push Notifications)
              ↓
    Success: ACK | Retryable: NACK+Requeue | Non-retryable: Reject→DLX
```

### Components

- **RabbitMQ Consumer**: Listens to `notifications.topic` exchange with DLX support
- **MongoDB Repository**: Persists notification records with status tracking
- **FCM Client**: Sends push notifications with intelligent error classification
- **Message Handler**: Orchestrates the flow with proper error handling

### Error Classification

Based on [Firebase official documentation](https://firebase.google.com/docs/cloud-messaging/error-codes):

**Retryable Errors** (NACK with requeue):

- `messaging/server-unavailable`
- `messaging/internal-error`
- `messaging/quota-exceeded`
- `UNAVAILABLE`, `INTERNAL`, `QUOTA_EXCEEDED`

**Non-retryable Errors** (Reject to DLX):

- `messaging/invalid-registration-token`
- `messaging/registration-token-not-registered`
- `messaging/invalid-argument`
- `messaging/authentication-error`
- `INVALID_ARGUMENT`, `UNREGISTERED`, `SENDER_ID_MISMATCH`

## Project Structure

```
gonotified/
├── cmd/
│   └── service/
│       └── main.go              # Entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── fcm/
│   │   ├── client.go            # FCM client
│   │   ├── errors.go            # Error classification
│   │   └── errors_test.go       # Error classification tests
│   ├── storage/
│   │   ├── repository.go        # Repository interface
│   │   ├── mongo.go             # MongoDB implementation
│   │   └── mongo_test.go        # Repository tests
│   ├── rabbit/
│   │   ├── consumer.go          # RabbitMQ consumer
│   │   ├── setup.go             # Topology setup
│   │   └── consumer_test.go     # Consumer tests
│   ├── handler/
│   │   ├── handler.go           # Message handler
│   │   └── handler_test.go      # Handler tests
│   └── models/
│       └── message.go           # Data models
├── scripts/
│   └── publish-test-message.sh  # Test message publisher
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

## Prerequisites

1. **Firebase Service Account JSON**

   - Go to [Firebase Console](https://console.firebase.google.com/)
   - Project Settings → Service Accounts
   - Generate new private key
   - Save as `firebase-adminsdk.json` in project root

2. **Docker & Docker Compose**

   - Docker 20.10+
   - Docker Compose 2.0+

3. **Go 1.21+** (for local development)

## Quick Start

### 1. Setup Firebase Credentials

```bash
# Place your Firebase service account JSON in the project root
cp /path/to/your/firebase-credentials.json ./firebase-adminsdk.json
```

### 2. Start Services

```bash
# Build and start all services
docker compose up --build

# Or run in detached mode
docker compose up -d --build
```

This will start:

- **RabbitMQ** on ports 5672 (AMQP) and 15672 (Management UI)
- **MongoDB** on port 27017
- **GoNotified Service** (consumer)
- **Publisher** (helper container for testing)

### 3. Verify Services

```bash
# Check service logs
docker compose logs -f service

# Check RabbitMQ Management UI
open http://localhost:15672
# Login: guest / guest

# Check MongoDB
docker compose exec mongodb mongosh gonotified
```

### 4. Publish Test Message

```bash
# Option 1: Using the helper script
docker compose exec publisher sh /scripts/publish-test-message.sh

# Option 2: Using RabbitMQ Management UI
# Go to http://localhost:15672 → Exchanges → notifications.topic → Publish message
```

**Test Message Format:**

```json
{
  "device_token": "YOUR_FCM_DEVICE_TOKEN",
  "title": "Test Notification",
  "body": "This is a test message",
  "data": {
    "key1": "value1",
    "key2": "value2"
  }
}
```

## Configuration

Environment variables (see `docker-compose.yml`):

| Variable                         | Default                              | Description                           |
| -------------------------------- | ------------------------------------ | ------------------------------------- |
| `RABBITMQ_URL`                   | `amqp://guest:guest@localhost:5672/` | RabbitMQ connection URL               |
| `RABBITMQ_EXCHANGE`              | `notifications.topic`                | Main exchange name                    |
| `RABBITMQ_EXCHANGE_TYPE`         | `topic`                              | Exchange type                         |
| `RABBITMQ_QUEUE`                 | `notifications.queue`                | Main queue name                       |
| `RABBITMQ_ROUTING_KEY`           | `notification.#`                     | Routing key pattern                   |
| `RABBITMQ_DLX_EXCHANGE`          | `notifications.dlx`                  | Dead letter exchange                  |
| `RABBITMQ_DLX_QUEUE`             | `notifications.dlq`                  | Dead letter queue                     |
| `MONGO_URI`                      | `mongodb://localhost:27017`          | MongoDB connection URI                |
| `MONGO_DATABASE`                 | `gonotified`                         | MongoDB database name                 |
| `MONGO_COLLECTION`               | `notifications`                      | MongoDB collection name               |
| `GOOGLE_APPLICATION_CREDENTIALS` | (required)                           | Path to Firebase service account JSON |
| `LOG_LEVEL`                      | `info`                               | Logging level                         |

## Development

### Local Development

```bash
# Install dependencies
go mod download

# Run tests
go test ./...

# Run specific package tests
go test ./internal/fcm -v

# Build locally
go build -o gonotified ./cmd/service

# Run locally (requires RabbitMQ, MongoDB, and FCM credentials)
export GOOGLE_APPLICATION_CREDENTIALS=./firebase-adminsdk.json
export RABBITMQ_URL=amqp://guest:guest@localhost:5672/
export MONGO_URI=mongodb://localhost:27017
./gonotified
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run with verbose output
go test -v ./...

# Run specific test
go test -v -run TestClassifyError ./internal/fcm
```

### Integration Tests

For full integration tests with real RabbitMQ and MongoDB instances, consider using [testcontainers-go](https://github.com/testcontainers/testcontainers-go):

```go
// Example (not implemented in this lean version)
import "github.com/testcontainers/testcontainers-go"

func TestIntegration(t *testing.T) {
    // Start MongoDB container
    mongoC, _ := testcontainers.GenericContainer(ctx, ...)

    // Start RabbitMQ container
    rabbitC, _ := testcontainers.GenericContainer(ctx, ...)

    // Run tests against real services
}
```

## Monitoring

### RabbitMQ Management UI

Access at http://localhost:15672 (guest/guest)

- **Exchanges**: View `notifications.topic` and `notifications.dlx`
- **Queues**: Monitor `notifications.queue` and `notifications.dlq`
- **Messages**: Inspect messages in DLQ for non-retryable failures

### MongoDB

```bash
# Connect to MongoDB
docker compose exec mongodb mongosh gonotified

# Query notifications
db.notifications.find().pretty()

# Count by status
db.notifications.aggregate([
  { $group: { _id: "$status", count: { $sum: 1 } } }
])

# Find failed notifications
db.notifications.find({ status: "failed" }).pretty()
```

### Service Logs

```bash
# Follow service logs
docker compose logs -f service

# View last 100 lines
docker compose logs --tail=100 service
```

## Production Considerations

### Security

1. **Never commit `firebase-adminsdk.json`** - Add to `.gitignore`
2. **Use secrets management** in production (AWS Secrets Manager, HashiCorp Vault, etc.)
3. **Rotate credentials** regularly
4. **Use TLS** for RabbitMQ and MongoDB connections
5. **Network isolation** - Use private networks in production

### Scaling

1. **Horizontal scaling**: Run multiple service instances

   ```bash
   docker compose up --scale service=3
   ```

2. **RabbitMQ**: Use clustering for high availability
3. **MongoDB**: Use replica sets for redundancy
4. **Resource limits**: Set memory/CPU limits in production

### Monitoring & Alerting

1. **Metrics**: Integrate Prometheus for metrics collection
2. **Tracing**: Add OpenTelemetry for distributed tracing
3. **Alerting**: Monitor DLQ depth and alert on threshold
4. **Health checks**: Implement `/health` endpoint

### Error Handling

1. **DLQ Monitoring**: Regularly inspect dead letter queue
2. **Retry Strategy**: Implement exponential backoff for retryable errors
3. **Circuit Breaker**: Add circuit breaker for FCM calls
4. **Idempotency**: Ensure message processing is idempotent

## Troubleshooting

### Service won't start

```bash
# Check logs
docker compose logs service

# Common issues:
# 1. Missing Firebase credentials
# 2. RabbitMQ/MongoDB not ready (wait for health checks)
# 3. Port conflicts
```

### Messages not being consumed

```bash
# Check RabbitMQ queue
# http://localhost:15672 → Queues → notifications.queue

# Verify exchange binding
# http://localhost:15672 → Exchanges → notifications.topic → Bindings

# Check service logs
docker compose logs -f service
```

### FCM errors

```bash
# Check Firebase credentials
docker compose exec service ls -la /app/credentials/

# Verify credentials format
docker compose exec service cat /app/credentials/firebase-adminsdk.json | jq

# Check service logs for FCM errors
docker compose logs service | grep FCM
```

### Messages in DLQ

```bash
# View DLQ in RabbitMQ UI
# http://localhost:15672 → Queues → notifications.dlq

# Check MongoDB for failed messages
docker compose exec mongodb mongosh gonotified --eval 'db.notifications.find({status:"failed"}).pretty()'
```

## References

### Official Documentation

1. **Firebase Cloud Messaging**

   - [Error Codes](https://firebase.google.com/docs/cloud-messaging/error-codes)
   - [Admin SDK](https://firebase.google.com/docs/admin/setup)
   - [Best Practices](https://firebase.google.com/docs/cloud-messaging/scale-fcm)

2. **MongoDB Go Driver**

   - [Documentation](https://www.mongodb.com/docs/drivers/go/current/)
   - [Context Package](https://www.mongodb.com/docs/drivers/go/current/fundamentals/context/)

3. **RabbitMQ**
   - [Dead Letter Exchanges](https://www.rabbitmq.com/docs/dlx)
   - [Go Client](https://github.com/rabbitmq/amqp091-go)

## License

MIT License - See LICENSE file for details

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes with tests
4. Submit a pull request

## Support

For issues and questions:

- Open an issue on GitHub
- Check existing issues for solutions
- Review official documentation links above
