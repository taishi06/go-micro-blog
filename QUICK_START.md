# Quick Start Guide

## Prerequisites
- Go 1.19+
- MongoDB running on `localhost:27017`

## Getting Started (60 seconds)

### 1. Start MongoDB
```bash
mongod
```

### 2. Build and Run
```bash
cd /Users/christer.sayo/Desktop/go/go-mongo-app
./start.sh
```

Or manually:
```bash
go build -o go-mongo-app
./go-mongo-app
```

Server starts on `http://localhost:8080`

### 3. Test the API
In a new terminal:
```bash
./test-api.sh
```

## Key Commands

```bash
make build          # Build the application
make run            # Build and run
make test           # Run API tests
make fmt            # Format code
make clean          # Clean build files
```

## Quick API Examples

### Register
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "username": "user",
    "password": "pass123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "pass123"
  }'
```

### Create Post (replace TOKEN with your JWT)
```bash
curl -X POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer TOKEN" \
  -d '{
    "title": "My Post",
    "content": "Post content"
  }'
```

### Get All Posts
```bash
curl http://localhost:8080/api/posts
```

## Endpoints Summary

| Method | Path | Auth | Purpose |
|--------|------|------|---------|
| POST | `/api/auth/register` | ❌ | Register user |
| POST | `/api/auth/login` | ❌ | Login user |
| GET | `/api/posts` | ❌ | Get all posts |
| GET | `/api/posts/{id}` | ❌ | Get post by ID |
| POST | `/api/posts` | ✅ | Create post |
| PUT | `/api/posts/{id}` | ✅ | Update post |
| DELETE | `/api/posts/{id}` | ✅ | Delete post |
| GET | `/api/users/{id}` | ❌ | Get user profile |

## Architecture

```
main.go              ← Entry point, routes
├── config/          ← MongoDB connection
├── models/          ← Data structures
├── handlers/        ← HTTP handlers
├── middleware/      ← Auth middleware
├── database/        ← DB operations
└── utils/           ← Helpers (JWT, bcrypt)
```

## Features

✅ JWT Authentication (24-hour tokens)
✅ Bcrypt Password Hashing
✅ MongoDB Integration
✅ Full CRUD for Posts
✅ Ownership-Based Authorization
✅ User Profiles
✅ Clean Code Architecture
✅ Chi Router (lightweight & fast)

## Security Notes

⚠️ For Production:
- Change `JWT_SECRET` in `.env`
- Use HTTPS instead of HTTP
- Add rate limiting
- Enable CORS if needed
- Add input validation
- Use environment variables for config
- Add database indexes

## Troubleshooting

**MongoDB Connection Error?**
- Ensure MongoDB is running: `mongod`
- Check connection string in `.env`

**Port 8080 Already in Use?**
- Change PORT in `.env` file

**Token Expired?**
- Tokens expire after 24 hours
- Login again to get a new token

## What's Included

- ✅ 12 Go source files
- ✅ 8 REST API endpoints
- ✅ JWT authentication
- ✅ MongoDB integration
- ✅ Complete CRUD operations
- ✅ Authorization checks
- ✅ Comprehensive README
- ✅ Test API script
- ✅ Start script
- ✅ Makefile
- ✅ .env configuration

## Next Steps

1. Read the full README.md for detailed API documentation
2. Review the test-api.sh script to understand all endpoints
3. Modify models and handlers to add your own features
4. Add more security features for production use

Enjoy! 🚀
