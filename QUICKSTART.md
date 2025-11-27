# Quick Start Guide

Get the GoNotified service running in 5 minutes.

## Prerequisites

- Docker & Docker Compose installed
- Firebase service account JSON file

## Steps

### 1. Get Firebase Credentials

1. Go to [Firebase Console](https://console.firebase.google.com/)
2. Select your project (or create one)
3. Go to **Project Settings** → **Service Accounts**
4. Click **Generate New Private Key**
5. Save the file as `firebase-adminsdk.json` in the project root

### 2. Start Services

```bash
# Clone/navigate to the project
cd gonotified

# Start all services
docker compose up -d --build

# Wait for services to be healthy (30 seconds)
docker compose ps
```

### 3. Verify Services

```bash
# Check service logs
docker compose logs -f service

# You should see:
# - "connected to RabbitMQ"
# - "successfully connected to MongoDB"
# - "initialized FCM client"
# - "started consuming messages"
```

### 4. Send Test Notification

**Important**: Replace `YOUR_DEVICE_TOKEN` with a real FCM device token.

#### Option A: Using Helper Script

```bash
# Edit the script to add your device token
nano scripts/publish-test-message.sh
# Change: "YOUR_DEVICE_TOKEN_HERE" to your actual token

# Publish test message
docker compose exec publisher sh /scripts/publish-test-message.sh
```

#### Option B: Using RabbitMQ Management UI

1. Open http://localhost:15672 (guest/guest)
2. Go to **Exchanges** → **notifications.topic**
3. Expand **Publish message**
4. Set **Routing key**: `notification.push`
5. Set **Payload**:

```json
{
  "device_token": "YOUR_ACTUAL_FCM_TOKEN",
  "title": "Hello from GoNotified",
  "body": "This is a test notification",
  "data": {
    "test": "true"
  }
}
```

6. Click **Publish message**

#### Option C: Using curl

```bash
curl -u guest:guest -X POST \
  http://localhost:15672/api/exchanges/%2F/notifications.topic/publish \
  -H 'Content-Type: application/json' \
  -d '{
    "properties": {
      "delivery_mode": 2,
      "content_type": "application/json"
    },
    "routing_key": "notification.push",
    "payload": "{\"device_token\":\"YOUR_TOKEN\",\"title\":\"Test\",\"body\":\"Test message\"}",
    "payload_encoding": "string"
  }'
```

### 5. Verify Notification

**Check Service Logs:**

```bash
docker compose logs service | grep "successfully sent FCM notification"
```

**Check MongoDB:**

```bash
docker compose exec mongodb mongosh gonotified --eval 'db.notifications.find().pretty()'
```

You should see:

- `status: "sent"` for successful notifications
- `sent_at: ISODate(...)` timestamp

**Check RabbitMQ:**

- Go to http://localhost:15672 → **Queues**
- `notifications.queue` should show messages processed
- `notifications.dlq` will contain failed messages (if any)

## Troubleshooting

### Service won't start

```bash
# Check logs
docker compose logs service

# Common issues:
# 1. Missing firebase-adminsdk.json
# 2. Invalid credentials format
# 3. Port conflicts (5672, 15672, 27017)
```

### Message not received

```bash
# Check if message was published
# RabbitMQ UI → Exchanges → notifications.topic → Message rates

# Check if message is in queue
# RabbitMQ UI → Queues → notifications.queue

# Check service is consuming
docker compose logs service | grep "started consuming"
```

### FCM Error

```bash
# Check credentials are mounted
docker compose exec service ls -la /app/credentials/

# Verify JSON format
docker compose exec service cat /app/credentials/firebase-adminsdk.json | jq

# Check for FCM errors in logs
docker compose logs service | grep -i fcm
```

### Message in Dead Letter Queue

```bash
# View DLQ in RabbitMQ UI
# http://localhost:15672 → Queues → notifications.dlq

# Check error in MongoDB
docker compose exec mongodb mongosh gonotified --eval \
  'db.notifications.find({status:"failed"}).pretty()'
```

## Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Review [Architecture](#architecture) section
- Explore [Configuration](#configuration) options
- Set up [Monitoring](#monitoring)

## Clean Up

```bash
# Stop services
docker compose down

# Remove volumes (deletes MongoDB data)
docker compose down -v
```

## Getting a Test FCM Token

To get a device token for testing:

1. **Android**: Use Firebase Console → Cloud Messaging → Send test message
2. **iOS**: Use Firebase Console → Cloud Messaging → Send test message
3. **Web**: Implement FCM in a test web app and log the token

Or use the Firebase Admin SDK to send to a topic instead:

```json
{
  "topic": "test-topic",
  "title": "Test",
  "body": "Test message"
}
```

Note: The current implementation expects `device_token`. To support topics, modify `internal/fcm/client.go`.

## Support

- Issues: Open a GitHub issue
- Documentation: See [README.md](README.md)
- Firebase Docs: https://firebase.google.com/docs/cloud-messaging
