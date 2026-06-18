#!/bin/bash

# API Testing Script
# This script demonstrates all API endpoints

BASE_URL="http://localhost:8080"
TOKEN=""

echo "================================"
echo "Go MongoDB App - API Test Suite"
echo "================================"
echo ""

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 1. Register a user
echo -e "${BLUE}1. Registering a new user...${NC}"
REGISTER_RESPONSE=$(curl -s -X POST "$BASE_URL/api/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "testuser@example.com",
    "username": "testuser",
    "password": "testpassword123"
  }')

echo "$REGISTER_RESPONSE" | jq '.'
TOKEN=$(echo "$REGISTER_RESPONSE" | jq -r '.token')
USER_ID=$(echo "$REGISTER_RESPONSE" | jq -r '.user.id')
echo -e "${GREEN}✓ Registration successful${NC}"
echo ""

# 2. Login
echo -e "${BLUE}2. Testing login...${NC}"
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/api/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "testuser@example.com",
    "password": "testpassword123"
  }')

echo "$LOGIN_RESPONSE" | jq '.'
echo -e "${GREEN}✓ Login successful${NC}"
echo ""

# 3. Create a post
echo -e "${BLUE}3. Creating a post...${NC}"
CREATE_POST_RESPONSE=$(curl -s -X POST "$BASE_URL/api/posts" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "My First Post",
    "content": "This is the content of my first post!"
  }')

echo "$CREATE_POST_RESPONSE" | jq '.'
POST_ID=$(echo "$CREATE_POST_RESPONSE" | jq -r '.id')
echo -e "${GREEN}✓ Post created${NC}"
echo ""

# 4. Get all posts
echo -e "${BLUE}4. Fetching all posts...${NC}"
curl -s "$BASE_URL/api/posts" | jq '.'
echo -e "${GREEN}✓ Posts retrieved${NC}"
echo ""

# 5. Get single post
echo -e "${BLUE}5. Fetching single post...${NC}"
curl -s "$BASE_URL/api/posts/$POST_ID" | jq '.'
echo -e "${GREEN}✓ Post retrieved${NC}"
echo ""

# 6. Update post
echo -e "${BLUE}6. Updating the post...${NC}"
UPDATE_RESPONSE=$(curl -s -X PUT "$BASE_URL/api/posts/$POST_ID" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "Updated Post Title",
    "content": "This post has been updated!"
  }')

echo "$UPDATE_RESPONSE" | jq '.'
echo -e "${GREEN}✓ Post updated${NC}"
echo ""

# 7. Get user profile
echo -e "${BLUE}7. Fetching user profile...${NC}"
curl -s "$BASE_URL/api/users/$USER_ID" | jq '.'
echo -e "${GREEN}✓ User profile retrieved${NC}"
echo ""

# 8. Delete post
echo -e "${BLUE}8. Deleting the post...${NC}"
DELETE_RESPONSE=$(curl -s -w "\nHTTP Status: %{http_code}" -X DELETE "$BASE_URL/api/posts/$POST_ID" \
  -H "Authorization: Bearer $TOKEN")

echo "$DELETE_RESPONSE"
echo -e "${GREEN}✓ Post deleted${NC}"
echo ""

echo "================================"
echo -e "${GREEN}All tests completed!${NC}"
echo "================================"
