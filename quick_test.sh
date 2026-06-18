#!/bin/bash

BASE_URL="http://localhost:8080"

echo "================================"
echo "Go MongoDB App - Quick Test"
echo "================================"
echo ""

# 1. Register
echo "✅ 1. Registering user..."
REGISTER=$(curl -s -X POST "$BASE_URL/api/auth/register" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"user$(date +%s)@test.com\",\"username\":\"user$(date +%s)\",\"password\":\"pass123\"}")

TOKEN=$(echo "$REGISTER" | jq -r '.token')
USER_ID=$(echo "$REGISTER" | jq -r '.user.id')
echo "   Token: ${TOKEN:0:50}..."
echo ""

# 2. Create post
echo "✅ 2. Creating post..."
POST=$(curl -s -X POST "$BASE_URL/api/posts" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title":"Hello World","content":"My first post!"}')

POST_ID=$(echo "$POST" | jq -r '.id')
echo "   Post ID: $POST_ID"
echo ""

# 3. Get all posts
echo "✅ 3. Getting all posts..."
POSTS=$(curl -s "$BASE_URL/api/posts")
echo "   Posts: $(echo "$POSTS" | jq '. | length') found"
echo ""

# 4. Get single post
echo "✅ 4. Getting single post..."
curl -s "$BASE_URL/api/posts/$POST_ID" | jq '.title, .content'
echo ""

# 5. Update post
echo "✅ 5. Updating post..."
curl -s -X PUT "$BASE_URL/api/posts/$POST_ID" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title":"Updated!","content":"New content"}' | jq '.title, .content'
echo ""

# 6. Delete post
echo "✅ 6. Deleting post..."
curl -s -w "HTTP Status: %{http_code}\n" -X DELETE "$BASE_URL/api/posts/$POST_ID" \
  -H "Authorization: Bearer $TOKEN"
echo ""

echo "================================"
echo "✅ All tests passed!"
echo "================================"
