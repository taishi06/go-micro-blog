# How to Stop All Services

## Current Status

✅ **All services are currently stopped**

---

## To Stop Services When Running

### Method 1: Stop Individual Services by Name

**Stop Go Application:**

```bash
# Find the process
ps aux | grep go-mongo-app | grep -v grep

# Then kill with the PID (Process ID from first column)
kill <PID>

# Example: kill 12345
```

**Stop MongoDB:**

```bash
# Find the process
ps aux | grep mongod | grep -v grep

# Then kill with the PID
kill <PID>

# Example: kill 19800
```

### Method 2: Stop by Port

**Stop service using port 8080 (Go app):**

```bash
lsof -i :8080        # Find what's using port 8080
# Get the PID and kill it
kill <PID>
```

**Stop service using port 27017 (MongoDB):**

```bash
lsof -i :27017       # Find what's using port 27017
# Get the PID and kill it
kill <PID>
```

### Method 3: Stop MongoDB with Homebrew (recommended if installed)

```bash
brew services stop mongodb-community
```

### Method 4: Create a Stop Script

Save this as `stop_all.sh`:

```bash
#!/bin/bash

echo "Stopping Go MongoDB App services..."
echo ""

# Function to kill process if running
kill_process() {
    local pattern=$1
    local name=$2

    local pid=$(ps aux | grep "$pattern" | grep -v grep | awk '{print $2}')

    if [ -n "$pid" ]; then
        echo "Stopping $name (PID: $pid)..."
        kill $pid
        sleep 1
        echo "✓ $name stopped"
    else
        echo "  $name not running"
    fi
}

# Stop services
kill_process "go-mongo-app" "Go App"
kill_process "mongod" "MongoDB"

echo ""
echo "✅ All services stopped!"
```

Make it executable:

```bash
chmod +x stop_all.sh
./stop_all.sh
```

---

## Verify Services Are Stopped

```bash
# Check all services
ps aux | grep -E "go-mongo-app|mongod" | grep -v grep

# If empty output = successfully stopped ✓

# Or check ports
lsof -i :8080      # Should be empty
lsof -i :27017     # Should be empty
```

---

## Start Services Again

### Start MongoDB

```bash
mkdir -p ~/mongodb_data
mongod --dbpath ~/mongodb_data &
```

### Start Go Application

```bash
cd /Users/christer.sayo/Desktop/go/go-mongo-app
./go-mongo-app &
```

### Or use the provided start script

```bash
cd /Users/christer.sayo/Desktop/go/go-mongo-app
./start.sh
```

---

## Quick Reference

| Task                        | Command                                       |
| --------------------------- | --------------------------------------------- |
| **Find Go app PID**         | `ps aux \| grep go-mongo-app \| grep -v grep` |
| **Find MongoDB PID**        | `ps aux \| grep mongod \| grep -v grep`       |
| **Kill process**            | `kill <PID>`                                  |
| **Force kill**              | `kill -9 <PID>`                               |
| **Check port 8080**         | `lsof -i :8080`                               |
| **Check port 27017**        | `lsof -i :27017`                              |
| **Stop MongoDB (Homebrew)** | `brew services stop mongodb-community`        |

---

## Troubleshooting

**Port still in use after killing?**

```bash
# Force kill with -9
kill -9 <PID>
```

**Can't kill process (permission denied)?**

```bash
# Use sudo
sudo kill <PID>
```

**Find all processes you own:**

```bash
ps aux | grep $(whoami)
```

---

**Status**: ✅ All services are currently stopped
