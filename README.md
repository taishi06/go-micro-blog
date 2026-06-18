# Go MongoDB Application

A REST API built with Go, MongoDB, and JWT authentication for managing users and posts with full CRUD operations and authorization.

## Features

✅ **User Authentication**
- User registration with email and password hashing (bcrypt)
- User login with JWT token generation
- JWT token validation with 24-hour expiration

✅ **Authorization**
- Protected routes requiring valid JWT tokens
- Ownership-based authorization (users can only edit/delete their own posts)

✅ **Post Management**
- Create posts (authenticated users only)
- View all posts (public)
- View individual posts (public)
- Edit posts (authenticated owner only)
- Delete posts (authenticated owner only)

✅ **User Profiles**
- View user profile information by ID

## Prerequisites

- Go 1.19 or higher
- MongoDB 4.0 or higher running locally on `mongodb://localhost:27017`

## Installation

1. **Clone/navigate to the project directory**
```bash
cd go-mongo-app
```

2. **Install dependencies**
```bash
go mod download
```

3. **Start MongoDB** (if not already running)
```bash
mongod
```

4. **Build the application**
```bash
go build -o go-mongo-app
```

## Configuration

Edit the `.env` file to configure the application:

```
MONGODB_URI=mongodb://localhost:27017
DB_NAME=go_mongo_app
JWT_SECRET=your-secret-key-change-this-in-production
PORT=8080
```

**Important**: Change `JWT_SECRET` to a strong random string in production.

## Running the Application

```bash
./go-mongo-app
```

The server will start on `http://localhost:8080`

## API Endpoints

### Authentication

#### Register a New User
```bash
POST /api/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "username": "john_doe",
  "password": "securepassword"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "507f1f77bcf86cd799439011",
    "email": "user@example.com",
    "username": "john_doe"
  }
}
```

#### Login
```bash
POST /api/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword"
}
```

**Response:** Same as registration

### Posts

#### Create a Post (requires authentication)
```bash
POST /api/posts
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "My First Post",
  "content": "This is the content of my post"
}
```

**Response:**
```json
{
  "id": "507f1f77bcf86cd799439012",
  "title": "My First Post",
  "content": "This is the content of my post",
  "author_id": "507f1f77bcf86cd799439011",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### Get All Posts
```bash
GET /api/posts
```

**Response:**
```json
[
  {
    "id": "507f1f77bcf86cd799439012",
    "title": "My First Post",
    "content": "This is the content of my post",
    "author_id": "507f1f77bcf86cd799439011",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
]
```

#### Get a Single Post
```bash
GET /api/posts/{id}
```

**Response:** Single post object (same as above)

#### Update a Post (requires authentication & ownership)
```bash
PUT /api/posts/{id}
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "Updated Title",
  "content": "Updated content"
}
```

**Response:** Updated post object

#### Delete a Post (requires authentication & ownership)
```bash
DELETE /api/posts/{id}
Authorization: Bearer <token>
```

**Response:** HTTP 204 No Content

### Users

#### Get User Profile
```bash
GET /api/users/{id}
```

**Response:**
```json
{
  "id": "507f1f77bcf86cd799439011",
  "email": "user@example.com",
  "username": "john_doe",
  "created_at": "2024-01-15T10:30:00Z"
}
```

## Testing with cURL

### 1. Register a user
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "username": "testuser",
    "password": "password123"
  }'
```

### 2. Login
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

Save the returned token for authenticated requests.

### 3. Create a post
```bash
curl -X POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{
    "title": "Hello World",
    "content": "This is my first post!"
  }'
```

### 4. Get all posts
```bash
curl http://localhost:8080/api/posts
```

### 5. Update a post
```bash
curl -X PUT http://localhost:8080/api/posts/<post-id> \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{
    "title": "Updated Title",
    "content": "Updated content"
  }'
```

### 6. Delete a post
```bash
curl -X DELETE http://localhost:8080/api/posts/<post-id> \
  -H "Authorization: Bearer <your-token>"
```

## Project Structure

```
go-mongo-app/
├── main.go              # Application entry point
├── config/              # Configuration and MongoDB setup
│   └── config.go
├── models/              # Data structures
│   ├── user.go
│   └── post.go
├── handlers/            # HTTP request handlers
│   ├── auth.go
│   ├── posts.go
│   └── users.go
├── middleware/          # Authentication middleware
│   └── auth.go
├── database/            # Database operations
│   ├── user.go
│   └── post.go
├── utils/               # Utility functions
│   ├── hash.go         # Password hashing
│   └── jwt.go          # JWT token handling
├── .env                 # Environment configuration
└── README.md
```

## Error Handling

The API returns appropriate HTTP status codes:
- **201 Created**: Resource created successfully
- **204 No Content**: Deletion successful
- **400 Bad Request**: Invalid request data
- **401 Unauthorized**: Missing or invalid authentication
- **403 Forbidden**: Access denied (e.g., trying to edit another user's post)
- **404 Not Found**: Resource not found
- **409 Conflict**: Resource already exists (e.g., duplicate email)
- **500 Internal Server Error**: Server error

## Security Notes

⚠️ **Important for Production**:
1. Change the `JWT_SECRET` to a strong random string
2. Use HTTPS instead of HTTP
3. Implement rate limiting
4. Add CORS if needed
5. Validate and sanitize all inputs
6. Use environment-specific configuration
7. Add database indexes for frequently queried fields
8. Implement password requirements (complexity, length)
9. Add email verification
10. Implement refresh tokens for better security

## Development

To modify the application:

1. **Add new endpoints**: Create handlers in the `handlers/` directory
2. **Add database operations**: Extend `database/` package
3. **Modify models**: Update structs in `models/` directory
4. **Add middleware**: Extend `middleware/auth.go` or create new middleware

Rebuild with `go build -o go-mongo-app`

## Dependencies

- `go.mongodb.org/mongo-driver` - MongoDB driver
- `github.com/golang-jwt/jwt/v5` - JWT token handling
- `golang.org/x/crypto` - Password hashing (bcrypt)
- `github.com/go-chi/chi/v5` - HTTP router
- `github.com/joho/godotenv` - Environment variable loading

## License

MIT
