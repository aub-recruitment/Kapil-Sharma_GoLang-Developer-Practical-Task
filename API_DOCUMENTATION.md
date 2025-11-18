# Streaming Platform API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
All protected endpoints require a JWT token in the Authorization header:
```
Authorization: Bearer <access_token>
```

## Rate Limiting
- **Anonymous Users**: 100 requests/hour (by IP)
- **Authenticated Users**: 1000 requests/hour (by user ID)

---

## Authentication Endpoints

### Register User
**POST** `/auth/register`

Create a new user account.

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123",
  "first_name": "John",
  "last_name": "Doe"
}
```

**Response (201):**
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "user": {
      "id": "uuid",
      "email": "user@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "bio": "",
      "profile_picture": "",
      "phone_number": "",
      "is_admin": false,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    },
    "tokens": {
      "access_token": "jwt_token",
      "refresh_token": "jwt_refresh_token",
      "expires_at": 1234567890
    }
  }
}
```

### Login
**POST** `/auth/login`

Authenticate user and receive JWT tokens.

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123"
}
```

**Response (200):** Same structure as register.

### Refresh Token
**POST** `/auth/refresh`

Get new tokens using refresh token.

**Request Body:**
```json
{
  "refresh_token": "jwt_refresh_token"
}
```

---

## User Profile Endpoints (Authenticated)

### Get Profile
**GET** `/users/profile`

Get authenticated user's profile.

### Update Profile
**PUT** `/users/profile`

**Request Body:**
```json
{
  "first_name": "John",
  "last_name": "Doe",
  "bio": "Movie enthusiast",
  "profile_picture": "https://example.com/avatar.jpg",
  "phone_number": "+1234567890"
}
```

### Change Password
**POST** `/users/change-password`

**Request Body:**
```json
{
  "current_password": "OldPass123",
  "new_password": "NewPass456"
}
```

---

## Subscription Plans Endpoints

### Get All Plans (Public)
**GET** `/plans`

Returns all active subscription plans.

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "name": "Basic",
      "description": "Basic streaming plan",
      "price": 9.99,
      "validity_days": 30,
      "access_level": "basic",
      "max_devices_allowed": 2,
      "resolution": "720p",
      "is_active": true
    }
  ]
}
```

### Get Plan by ID (Public)
**GET** `/plans/{id}`

### Create Plan (Admin)
**POST** `/admin/plans`

**Request Body:**
```json
{
  "name": "Premium",
  "description": "Premium streaming with 4K",
  "price": 19.99,
  "validity_days": 30,
  "access_level": "premium",
  "max_devices_allowed": 4,
  "resolution": "4K"
}
```

### Update Plan (Admin)
**PUT** `/admin/plans/{id}`

### Delete Plan (Admin)
**DELETE** `/admin/plans/{id}`

---

## User Subscription Endpoints (Authenticated)

### Subscribe to Plan
**POST** `/subscriptions`

**Request Body:**
```json
{
  "plan_id": "uuid",
  "payment_id": "payment_123",
  "auto_renew": true
}
```

### Get My Subscriptions
**GET** `/subscriptions`

Get all subscriptions (history) for the authenticated user.

### Get Active Subscription
**GET** `/subscriptions/active`

### Cancel Subscription
**POST** `/subscriptions/{id}/cancel`

---

## Active Sessions Endpoints (Authenticated)

### Register Session
**POST** `/sessions`

**Request Body:**
```json
{
  "device_id": "device_abc123",
  "device_name": "iPhone 15",
  "device_type": "mobile"
}
```

### Get Active Sessions
**GET** `/sessions`

### Remove Session
**DELETE** `/sessions/{deviceId}`

---

## Content Endpoints

### List Content (Public/Authenticated)
**GET** `/content`

**Query Parameters:**
- `type`: movie, series, documentary, short
- `genre`: genre UUID
- `access_level`: free, basic, premium
- `featured`: true/false
- `search`: search term
- `page`: page number (default: 1)
- `page_size`: items per page (default: 20)

**Response (200):**
```json
{
  "success": true,
  "data": [...],
  "page": 1,
  "page_size": 20,
  "total_count": 100,
  "total_pages": 5
}
```

### Get Content by ID (Public/Authenticated)
**GET** `/content/{id}`

### Get Public Content (Public)
**GET** `/content/public`

Returns trailers and publicly accessible content.

### Get Featured Content (Public)
**GET** `/content/featured`

### Stream Content (Authenticated)
**GET** `/content/{id}/stream`

Returns streaming URL if user has sufficient subscription level.

**Response (200):**
```json
{
  "success": true,
  "data": {
    "video_url": "https://cdn.example.com/video.mp4",
    "title": "Movie Title",
    "resolution": "1080p"
  }
}
```

### Get All Genres (Public)
**GET** `/genres`

---

## Admin Content Management

### Create Genre
**POST** `/admin/genres`

**Request Body:**
```json
{
  "name": "Action",
  "description": "Action movies and series"
}
```

### Create Content
**POST** `/admin/content`

**Request Body:**
```json
{
  "title": "Epic Movie",
  "description": "An epic movie",
  "content_type": "movie",
  "genre_ids": ["uuid1", "uuid2"],
  "access_level": "premium",
  "is_public": false,
  "thumbnail": "https://example.com/thumb.jpg",
  "video_url": "https://cdn.example.com/video.mp4",
  "trailer_url": "https://cdn.example.com/trailer.mp4",
  "duration_minutes": 120,
  "release_date": "2024-01-01T00:00:00Z",
  "director": "John Director",
  "cast": "Actor 1, Actor 2",
  "language": "English",
  "subtitles_available": true,
  "is_featured": true
}
```

### Update Content
**PUT** `/admin/content/{id}`

### Delete Content
**DELETE** `/admin/content/{id}`

### Create Season (for Series)
**POST** `/admin/content/{id}/seasons`

**Request Body:**
```json
{
  "season_number": 1,
  "title": "Season 1",
  "description": "First season",
  "release_date": "2024-01-01T00:00:00Z"
}
```

### Create Episode
**POST** `/admin/seasons/{seasonId}/episodes`

**Request Body:**
```json
{
  "episode_number": 1,
  "title": "Pilot",
  "description": "First episode",
  "duration_minutes": 45,
  "video_url": "https://cdn.example.com/s01e01.mp4",
  "thumbnail": "https://example.com/ep1_thumb.jpg",
  "release_date": "2024-01-01T00:00:00Z"
}
```

---

## Watch History Endpoints (Authenticated)

### Update Watch Progress
**POST** `/watch-history/progress`

**Request Body:**
```json
{
  "content_id": "uuid",
  "episode_id": "uuid (optional for series)",
  "progress_seconds": 3600,
  "total_duration_seconds": 7200,
  "device_id": "device_abc"
}
```

### Get Watch History
**GET** `/watch-history`

**Query Parameters:**
- `page`: page number
- `page_size`: items per page

### Get Continue Watching
**GET** `/watch-history/continue`

Returns content that user started but hasn't finished.

**Query Parameters:**
- `limit`: max items (default: 10)

### Get Recently Watched
**GET** `/watch-history/recent`

**Query Parameters:**
- `limit`: max items (default: 10)

### Get Completed Content
**GET** `/watch-history/completed`

**Query Parameters:**
- `limit`: max items (default: 20)

### Delete Watch History Entry
**DELETE** `/watch-history/{id}`

### Get Recommendations
**GET** `/watch-history/recommendations`

Returns personalized content recommendations based on watch history.

**Query Parameters:**
- `limit`: max recommendations (default: 10)

### Get Content Progress
**GET** `/watch-history/content/{contentId}`

Get watch progress for specific content.

**Query Parameters:**
- `episodeId`: optional, for series episodes

---

## Error Responses

### 400 Bad Request
```json
{
  "success": false,
  "error": [
    {
      "field": "email",
      "message": "Invalid email format"
    }
  ]
}
```

### 401 Unauthorized
```json
{
  "success": false,
  "error": "Authentication required"
}
```

### 403 Forbidden
```json
{
  "success": false,
  "error": "Your subscription does not allow access to this content"
}
```

### 404 Not Found
```json
{
  "success": false,
  "error": "Resource not found"
}
```

### 409 Conflict
```json
{
  "success": false,
  "error": "Maximum device limit reached"
}
```

---

## Access Control Rules

- **Free Content**: Accessible by all users (including unauthenticated for public content)
- **Basic Content**: Requires Basic or Premium subscription
- **Premium Content**: Requires Premium subscription only

## Health Check

**GET** `/health`

```json
{
  "success": true,
  "data": {
    "status": "ok",
    "time": "2024-01-01T00:00:00Z"
  }
}
```
