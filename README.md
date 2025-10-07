# Message Sending Service

A message processing microservice that handles reliable delivery of queued messages. Operates as an independent module within larger application ecosystems - other systems create messages, this service ensures delivery.

## Service Overview

**Purpose**: Message delivery processor (not message creator)
- Processes queued messages from database every 2 minutes  
- Sends via webhook to external SMS/email gateways
- Tracks delivery status and prevents duplicates
- Provides REST API for monitoring and control

**Enterprise Patterns**: Separation of concerns, idempotency, fault tolerance, observability

## Installation & Setup

### 1. Clone Repository

```bash
git clone <repository-url>
cd diceus-test
```

### 2. Setup MySQL Environment

Create a MySQL instance (Docker recommended):

```bash
# Option 1: Use existing MySQL
# Ensure MySQL is running on localhost:3306 with root/password1

# Option 2: Create new MySQL container
docker run -d \
  --name mysql-for-messaging \
  -e MYSQL_ROOT_PASSWORD=password1 \
  -e MYSQL_DATABASE=diceus_test \
  -p 3306:3306 \
  mysql:8.0
```

Initialize the database:

```bash
mysql -u root -ppassword1 -h 127.0.0.1 -P 3306 < scripts/init.sql
```

### 3. Configure Environment

```bash
cp .env.example .env
# Edit .env with your webhook URL and authentication key
```

### 4. Run Application

#### Option A: Docker Compose (Recommended)

```bash
# Load environment variables and start
source .env
docker compose up -d

# Check status
docker compose ps
docker compose logs app
```

#### Option B: Manual Execution

```bash
# Install dependencies
go mod tidy

# Build and run
go build -o message-service ./cmd
source .env
./message-service
```

### 5. Verify Installation

```bash
# Run automated tests
./test.sh

# Manual verification
curl http://localhost:8081/health
curl http://localhost:8081/api/messages/status
```

## Service Features

-   **Automatic Processing**: Processes 2 messages every 2 minutes
-   **Auto-Start**: Service begins processing immediately upon deployment
-   **Duplicate Prevention**: Ensures messages are sent only once
-   **Status Tracking**: Maintains delivery status in database
-   **Redis Caching**: Caches message metadata for performance
-   **REST API**: Provides service control and monitoring endpoints
-   **Health Monitoring**: Standard health check endpoint for load balancers
-   **Swagger Documentation**: API documentation at `/swagger/index.html`

## API Endpoints

| Endpoint               | Method | Description                     |
| ---------------------- | ------ | ------------------------------- |
| `/health`              | GET    | Health check for monitoring     |
| `/api/messages/status` | GET    | Get service running status      |
| `/api/messages/start`  | POST   | Start message processing        |
| `/api/messages/stop`   | POST   | Stop message processing         |
| `/api/messages/sent`   | GET    | List successfully sent messages |

## Message Data Flow

Messages enter the system through external applications inserting records into the `messages` table:

```sql
-- Example: E-commerce order confirmation
INSERT INTO messages (`to`, content) VALUES ('+1234567890', 'Order #12345 shipped!');

-- Example: Marketing campaign
INSERT INTO messages (`to`, content)
SELECT phone_number, 'Flash sale - 50% off!'
FROM customers
WHERE marketing_opt_in = true;

-- Example: Appointment reminder
INSERT INTO messages (`to`, content) VALUES ('+1234567890', 'Appointment tomorrow 2pm');
```

The service automatically:

1. Detects new unsent messages (`is_sent = FALSE`)
2. Processes them in batches of 2 every 2 minutes
3. Sends HTTP requests to configured webhook endpoint
4. Updates database with delivery status and external message IDs
5. Caches delivery metadata in Redis for fast lookups

## Testing

The `test.sh` script verifies core functionality:

```bash
./test.sh
```

This checks:

-   Application health and availability
-   Service auto-start behavior
-   Message processing functionality
-   API endpoint responses
-   Integration with external webhook

## Integration Examples

### Web Application Integration

```javascript
// Frontend triggers message via API
fetch("/api/notifications", {
    method: "POST",
    body: JSON.stringify({
        userId: 123,
        type: "order_confirmation",
        orderId: "ORD-456",
    }),
});
// Backend inserts message record, this service delivers it
```

### CRM Integration

```sql
-- Database trigger for customer status changes
CREATE TRIGGER customer_welcome
AFTER INSERT ON customers
FOR EACH ROW
INSERT INTO messages (`to`, content)
VALUES (NEW.phone, 'Welcome to our platform!');
```

### Marketing Automation

```sql
-- Scheduled campaign via cron job
INSERT INTO messages (`to`, content)
SELECT phone, 'Weekly newsletter available'
FROM customers
WHERE newsletter_subscribed = true;
```

This modular design allows the message service to serve multiple applications while maintaining clean separation of concerns and enabling independent scaling and deployment.
