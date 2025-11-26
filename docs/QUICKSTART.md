# 🚀 Quick Start Guide

## Prerequisites
- Docker Desktop installed and running
- (Optional) mosquitto-clients for testing

## Step 1: Start the System

```bash
# Navigate to project directory
cd d:/Apps/project_iot

# Start all services
docker-compose up -d

# Check if all services are running
docker-compose ps
```

Expected output:
```
NAME                  STATUS    PORTS
iot-postgres          Up        0.0.0.0:5432->5432/tcp
iot-mosquitto         Up        0.0.0.0:1883->1883/tcp, 0.0.0.0:9001->9001/tcp
iot-python-ingest     Up        0.0.0.0:8000->8000/tcp
iot-go-backend        Up        0.0.0.0:8080->8080/tcp
iot-nextjs-dashboard  Up        0.0.0.0:3000->3000/tcp
```

## Step 2: Access the Dashboard

Open your browser to: **http://localhost:3000**

You should see the IoT Dashboard with a beautiful dark theme!

## Step 3: Send Test Data

### Option A: Using mosquitto_pub (Recommended)

```bash
# Install mosquitto-clients if needed
# Windows: choco install mosquitto
# Linux: sudo apt-get install mosquitto-clients
# Mac: brew install mosquitto

# Publish a test message
mosquitto_pub -h localhost -t /iot/device1/sensor -m '{
  "temperature": 25.5,
  "humidity": 60,
  "soil": 30,
  "ph": 7.0
}'
```

### Option B: Using Python Script

Create a file `test_mqtt.py`:

```python
import paho.mqtt.client as mqtt
import json
import time
import random

client = mqtt.Client()
client.connect("localhost", 1883, 60)

# Send 10 messages
for i in range(10):
    payload = {
        "temperature": round(20 + random.uniform(0, 10), 2),
        "humidity": round(50 + random.uniform(0, 30), 2),
        "soil": round(20 + random.uniform(0, 40), 2),
        "ph": round(6.5 + random.uniform(0, 1), 2)
    }
    
    client.publish("/iot/device1/sensor", json.dumps(payload))
    print(f"Sent: {payload}")
    time.sleep(2)

client.disconnect()
```

Run it:
```bash
pip install paho-mqtt
python test_mqtt.py
```

## Step 4: Watch Real-time Updates

1. Go to the dashboard: http://localhost:3000
2. You should see "device1" appear in the device list
3. Click on the device to see detailed charts
4. Watch the charts update in real-time as you send more MQTT messages!

## Step 5: Test the API

```bash
# Get all devices
curl http://localhost:8080/api/devices

# Get latest reading
curl http://localhost:8080/api/devices/device1/latest

# Get sensor logs
curl http://localhost:8080/api/devices/device1/logs?limit=10
```

## Troubleshooting

### Services not starting?

```bash
# Check logs
docker-compose logs -f

# Restart services
docker-compose restart

# Rebuild if needed
docker-compose down
docker-compose up --build -d
```

### Dashboard not loading?

1. Check if Next.js service is running: `docker-compose ps`
2. Check logs: `docker-compose logs nextjs-dashboard`
3. Try accessing directly: http://localhost:3000

### MQTT not working?

1. Check if Mosquitto is running: `docker-compose ps mosquitto`
2. Test connection: `mosquitto_pub -h localhost -t test -m "hello"`
3. Check logs: `docker-compose logs mosquitto`

### Database connection issues?

1. Check if PostgreSQL is running: `docker-compose ps postgres`
2. Check logs: `docker-compose logs postgres`
3. Verify connection: 
```bash
docker exec -it iot-postgres psql -U iot_app -d iot_monitoring
```

## Stopping the System

```bash
# Stop all services
docker-compose down

# Stop and remove volumes (⚠️ deletes all data)
docker-compose down -v
```

## Next Steps

1. ✅ Read the full [README.md](../README.md)
2. ✅ Check [API Documentation](API.md)
3. ✅ Review [Walkthrough](../walkthrough.md)
4. ✅ Customize the `.env` file
5. ✅ Add more devices and sensors!

## Default Credentials

- **Admin Username**: `admin`
- **Admin Password**: `admin123`

⚠️ **Change these in production!**

## Useful Commands

```bash
# View all logs
docker-compose logs -f

# View specific service logs
docker-compose logs -f python-ingest
docker-compose logs -f go-backend
docker-compose logs -f nextjs-dashboard

# Restart a service
docker-compose restart python-ingest

# Check service status
docker-compose ps

# Execute command in container
docker exec -it iot-postgres psql -U iot_app -d iot_monitoring
```

## Success Indicators

✅ Dashboard loads at http://localhost:3000
✅ API responds at http://localhost:8080/health
✅ Python service responds at http://localhost:8000/health
✅ MQTT messages create devices automatically
✅ Real-time updates appear in dashboard
✅ Charts show historical data

**You're all set! Happy monitoring! 🎉**
