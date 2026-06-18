#!/bin/bash

# Quick Start Guide for Go MongoDB Application

echo "================================"
echo "Go MongoDB Application - Quick Start"
echo "================================"
echo ""

# Check if MongoDB is running
echo "1. Checking MongoDB connection..."
if ! mongosh --eval "db.version()" > /dev/null 2>&1; then
    echo "⚠️  MongoDB is not running. Please start MongoDB with: mongod"
    echo "   Then run this script again."
    exit 1
fi
echo "✓ MongoDB is running"
echo ""

# Build the application
echo "2. Building the application..."
if go build -o go-mongo-app; then
    echo "✓ Build successful"
else
    echo "✗ Build failed"
    exit 1
fi
echo ""

# Start the server
echo "3. Starting the server..."
echo "   Server will run on http://localhost:8080"
echo "   Press Ctrl+C to stop"
echo ""
./go-mongo-app
