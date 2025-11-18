# Streaming Platform Architecture

## Table of Contents
1. [Setup Instructions](#setup-instructions)
2. [Architecture Overview](#architecture-overview)
3. [Project Structure](#project-structure)
4. [Think Pieces](#think-pieces)
5. [AI Tooling Disclosure](#ai-tooling-disclosure)

---

## Setup Instructions

### Prerequisites
- Go 1.21 or higher
- SQLite3 (default database)

### Installation

1. **Clone the repository**
```bash
git clone <repository-url>
cd streaming-platform
```

2. **Install dependencies**
```bash
go mod tidy
```

3. **Configure environment** (optional)
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Run the application**
```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

5. **Run tests**
```bash
go test ./... -v
```

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| PORT | 8080 | Server port |
| DATABASE_URL | ./streaming.db | SQLite database path |
| JWT_SECRET | default-secret-key | JWT signing key |
| JWT_EXPIRY_HOURS | 24 | Access token expiry |
| JWT_REFRESH_EXPIRY_DAYS | 7 | Refresh token expiry |
| ANON_RATE_LIMIT | 100 | Requests/hour for anonymous users |
| USER_RATE_LIMIT | 1000 | Requests/hour for authenticated users |

---

## Architecture Overview

This is a **layered architecture** backend built with Go, following clean architecture principles for maintainability and testability. The system is designed to handle subscription-based video streaming with features including:

- **JWT-based authentication** with refresh token rotation
- **Role-based access control** (User/Admin)
- **Subscription-tier content access** (Free/Basic/Premium)
- **Device session management** with concurrent streaming limits
- **Watch history tracking** with progress persistence
- **Content recommendation engine** based on viewing patterns
- **Rate limiting** for both anonymous and authenticated users

The architecture separates concerns into distinct layers: **Handlers** (HTTP interface), **Services** (business logic), **Models** (data structures), and **Database** (persistence). This separation allows for independent testing, easy scaling of individual components, and clear boundaries between concerns.

---

## Project Structure

```
streaming-platform/
├── cmd/
│   └── api/
│       └── main.go           # Application entry point
├── internal/
│   ├── config/               # Configuration management
│   ├── database/             # Database connection and migrations
│   ├── handlers/             # HTTP request handlers (controllers)
│   │   ├── auth_handler.go
│   │   ├── content_handler.go
│   │   ├── subscription_handler.go
│   │   ├── watch_history_handler.go
│   │   └── dto.go            # Request/Response DTOs
│   ├── middleware/           # HTTP middleware (auth, rate limiting)
│   ├── models/               # Database models (entities)
│   │   ├── user.go
│   │   ├── subscription.go
│   │   ├── content.go
│   │   └── watch_history.go
│   ├── services/             # Business logic layer
│   │   ├── auth_service.go
│   │   ├── content_service.go
│   │   ├── subscription_service.go
│   │   └── watch_history_service.go
│   └── utils/                # Utility functions (response helpers)
├── pkg/
│   ├── jwt/                  # JWT token management
│   └── validator/            # Custom struct validation
├── test/                     # Test fixtures
├── go.mod
├── go.sum
├── .env.example
├── .gitignore
├── API_DOCUMENTATION.md
└── Architecture.md
```

---

## Think Pieces

### 1. What parts of your architecture would you scale independently and how?

**Components to scale independently:**

- **Content Delivery (Video Streaming)**: Deploy a CDN (CloudFront, Akamai) to handle video delivery. The backend only manages metadata and access control, not actual video bytes.

- **Authentication Service**: Can be extracted into a microservice with its own database replica. Use Redis for token blacklisting and session caching.

- **Watch History & Analytics**: This is a write-heavy service. Scale horizontally with message queues (Kafka/RabbitMQ) for async processing. Use separate read replicas for analytics queries.

- **Content Catalog Service**: Scale read operations with caching (Redis) and read replicas. Most queries are reads, so optimize for that pattern.

- **Subscription Management**: Critical path - scale with redundant instances and dedicated database with strong consistency guarantees.

**Scaling Strategy:**
- Use Kubernetes for container orchestration
- Implement service mesh (Istio) for inter-service communication
- Database sharding by user_id for user-specific data (watch history, subscriptions)
- Event-driven architecture for loose coupling

### 2. How would you partition or archive watch history and analytical logs at scale?

**Partitioning Strategy:**

- **Time-based partitioning**: Partition watch_history table by month. Recent data (last 3 months) stays in hot storage, older data moves to cold storage.

```sql
-- Example partitioning scheme
watch_history_2024_01
watch_history_2024_02
...
```

- **User-based sharding**: For massive scale, shard by user_id hash to distribute load across database instances.

**Archival Strategy:**

- **Retention policy**:
  - Hot data: Last 90 days (SSD, high IOPS)
  - Warm data: 90 days - 1 year (standard storage)
  - Cold data: 1+ years (S3/GCS, compressed)

- **Aggregation**: Before archiving, aggregate detailed events into summary statistics:
  - Daily/weekly/monthly viewing summaries
  - Genre preferences
  - Peak viewing times

- **Implementation**:
  - Use TimescaleDB or ClickHouse for time-series data
  - Apache Kafka for event streaming
  - Apache Spark for batch processing and aggregation
  - Store archives in Parquet format on object storage

### 3. How would you optimize costs for video storage and high data transfer volumes?

**Storage Optimization:**

- **Adaptive bitrate encoding**: Store multiple quality versions (480p, 720p, 1080p, 4K) using efficient codecs (H.265/HEVC, AV1)
- **Intelligent transcoding**: Only encode to resolutions that users actually watch based on plan restrictions
- **Storage tiering**:
  - Hot content (new releases, popular): SSD storage
  - Warm content: Standard HDD
  - Cold content (rarely watched): Archive storage (S3 Glacier)

**Transfer Cost Optimization:**

- **Multi-CDN strategy**: Use multiple CDN providers, route based on cost and performance
- **Regional caching**: Deploy edge servers in high-traffic regions
- **Compression**: Use Brotli/gzip for API responses
- **Smart preloading**: Buffer only what user is likely to watch (based on progress patterns)
- **Peering agreements**: Direct interconnection with major ISPs
- **P2P delivery**: For popular content, use WebRTC-based P2P to offload CDN

**Cost Analysis:**
- Monitor cost-per-stream metrics
- Implement viewing pattern analysis to predict demand
- Use spot instances for transcoding jobs

### 4. How would you track active sessions efficiently?

**Current Implementation:**
Active sessions are tracked in the `active_sessions` table with device ID, subscription ID, and last_active timestamp.

**Production-Scale Improvements:**

- **Redis for session tracking**:
  ```
  Key: session:{subscription_id}:{device_id}
  Value: {device_info, ip, last_ping, stream_quality}
  TTL: 5 minutes (auto-cleanup stale sessions)
  ```

- **Heartbeat mechanism**: Client sends ping every 30 seconds to update session. If no ping for 2 minutes, session is considered inactive.

- **Session registry**: Use Redis Sorted Sets for O(1) session counting:
  ```
  ZADD subscription:{id}:sessions {timestamp} {device_id}
  ZCOUNT subscription:{id}:sessions (now-5min) +inf
  ```

- **Pub/Sub for real-time notifications**: When max devices reached, publish event to notify client.

- **Distributed locking**: Use Redis SETNX for atomic session registration to prevent race conditions.

### 5. How would you enforce concurrent streaming limits per subscription plan?

**Implementation Strategy:**

1. **Atomic Check-and-Register**:
```go
func (s *SessionManager) RegisterStream(subscriptionID, deviceID string) error {
    lock := s.redis.Lock("lock:sub:" + subscriptionID)
    defer lock.Unlock()

    count := s.redis.SCard("sessions:" + subscriptionID)
    if count >= maxDevices {
        return ErrMaxDevicesReached
    }

    s.redis.SAdd("sessions:" + subscriptionID, deviceID)
    return nil
}
```

2. **Graceful degradation**: When limit reached, offer options:
   - Force logout oldest device
   - Queue the request
   - Upgrade plan prompt

3. **Stream quality adjustment**: If approaching limits, consider reducing stream quality instead of blocking.

4. **Monitoring and alerts**:
   - Track concurrent session metrics
   - Alert on unusual patterns (potential credential sharing)
   - Implement device fingerprinting

5. **Edge enforcement**: CDN-level validation of session tokens to prevent unauthorized streams even if backend is compromised.

**Anti-sharing measures:**
- Geolocation tracking (flag if same account streams from distant locations simultaneously)
- Device fingerprinting
- Viewing pattern analysis

---

## AI Tooling Disclosure

This project was developed with the assistance of **Claude** as an AI assisted with:

- Code structure and architecture decisions
- Implementation of Go modules and packages
- Writing comprehensive unit tests
- Documentation generation
- Best practice recommendations for security and scalability

All code was reviewed and validated through automated testing and manual inspection. The architectural decisions and business logic reflect industry best practices for building scalable streaming platforms.

---

## Future Enhancements

1. **Email Notifications** (partially implemented):
   - Subscription expiry reminders
   - New content alerts based on user preferences
   - Account security notifications

2. **Advanced Features**:
   - Content search with Elasticsearch
   - User profiles (multiple profiles per account)
   - Parental controls
   - Offline downloads
   - Social features (sharing, reviews)

3. **Infrastructure**:
   - Kubernetes deployment configurations
   - CI/CD pipeline setup
   - Monitoring and observability (Prometheus, Grafana)
   - Log aggregation (ELK stack)
