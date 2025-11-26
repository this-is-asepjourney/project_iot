# API Documentation

## Base URLs

- **Go Backend API**: `http://localhost:8080`
- **Python Ingest Service**: `http://localhost:8000`
- **WebSocket**: `ws://localhost:8000/ws`

---

## Authentication

### Login

**Endpoint**: `POST /auth/login`

**Request Body**:
```json
{
  "username": "admin",
  "password": "admin123"
}
```

**Response**:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "uuid",
    "username": "admin",
    "email": "admin@iot-dashboard.local",
    "full_name": "System Administrator",
    "role": "admin",
    "is_active": true
  },
  "expires_at": "2025-11-26T14:30:00Z"
}
```

**Usage**:
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}'
```

---

## Device Endpoints

### Get All Devices

**Endpoint**: `GET /api/devices`

**Response**:
```json
{
  "devices": [
    {
      "id": "uuid",
      "device_id": "device1",
      "name": "Greenhouse Sensor 1",
      "description": "Temperature and humidity sensor",
      "location": "Greenhouse A - Section 1",
      "device_type": "sensor",
      "status": "online",
      "last_seen": "2025-11-25T14:30:00Z",
      "created_at": "2025-11-25T10:00:00Z",
      "updated_at": "2025-11-25T14:30:00Z"
    }
  ],
  "count": 1
}
```

### Get Device by ID

**Endpoint**: `GET /api/devices/:id`

**Parameters**:
- `id` - Device UUID or device_id string

**Response**:
```json
{
  "id": "uuid",
  "device_id": "device1",
  "name": "Greenhouse Sensor 1",
  "description": "Temperature and humidity sensor",
  "location": "Greenhouse A - Section 1",
  "device_type": "sensor",
  "status": "online",
  "last_seen": "2025-11-25T14:30:00Z"
}
```

### Get Latest Sensor Reading

**Endpoint**: `GET /api/devices/:id/latest`

**Response**:
```json
{
  "id": "uuid",
  "device_id": "uuid",
  "timestamp": "2025-11-25T14:30:00Z",
  "temperature": 25.5,
  "humidity": 60.0,
  "soil_moisture": 30.0,
  "ph_level": 7.0,
  "light_level": 1000.0,
  "pressure": 1013.25,
  "battery_level": 85.0
}
```

### Get Sensor Logs

**Endpoint**: `GET /api/devices/:id/logs`

**Query Parameters**:
- `limit` (optional, default: 100, max: 1000) - Number of records to return
- `offset` (optional, default: 0) - Pagination offset
- `start_time` (optional, RFC3339 format) - Start of time range
- `end_time` (optional, RFC3339 format) - End of time range

**Example**:
```bash
GET /api/devices/device1/logs?limit=50&start_time=2025-11-24T00:00:00Z&end_time=2025-11-25T00:00:00Z
```

**Response**:
```json
{
  "device_id": "device1",
  "logs": [
    {
      "id": "uuid",
      "device_id": "uuid",
      "timestamp": "2025-11-25T14:30:00Z",
      "temperature": 25.5,
      "humidity": 60.0,
      "soil_moisture": 30.0,
      "ph_level": 7.0
    }
  ],
  "count": 50,
  "start_time": "2025-11-24T00:00:00Z",
  "end_time": "2025-11-25T00:00:00Z",
  "limit": 50,
  "offset": 0
}
```

### Get Hourly Aggregates

**Endpoint**: `GET /api/devices/:id/hourly`

**Query Parameters**:
- `start_time` (optional, default: 7 days ago)
- `end_time` (optional, default: now)

**Response**:
```json
{
  "device_id": "device1",
  "aggregates": [
    {
      "device_id": "uuid",
      "bucket": "2025-11-25T14:00:00Z",
      "avg_temperature": 25.3,
      "min_temperature": 24.5,
      "max_temperature": 26.1,
      "avg_humidity": 61.2,
      "min_humidity": 58.0,
      "max_humidity": 65.0,
      "avg_soil_moisture": 30.5,
      "avg_ph_level": 7.0,
      "reading_count": 120
    }
  ],
  "count": 168,
  "start_time": "2025-11-18T14:00:00Z",
  "end_time": "2025-11-25T14:00:00Z"
}
```

### Get Daily Aggregates

**Endpoint**: `GET /api/devices/:id/daily`

**Query Parameters**:
- `start_time` (optional, default: 30 days ago)
- `end_time` (optional, default: now)

**Response**: Similar to hourly aggregates, but with daily buckets

---

## Alert Endpoints

### Get Recent Alerts

**Endpoint**: `GET /api/alerts`

**Query Parameters**:
- `limit` (optional, default: 50, max: 200)

**Response**:
```json
{
  "alerts": [
    {
      "id": "uuid",
      "device_id": "uuid",
      "alert_type": "temperature_high",
      "severity": "warning",
      "message": "Temperature exceeded threshold: 35.2°C",
      "is_acknowledged": false,
      "created_at": "2025-11-25T14:30:00Z"
    }
  ],
  "count": 5
}
```

---

## Health & Stats

### Health Check (Go Backend)

**Endpoint**: `GET /health`

**Response**:
```json
{
  "status": "healthy",
  "service": "iot-backend-api",
  "timestamp": "2025-11-25T14:30:00Z",
  "database_connected": true
}
```

### Health Check (Python Ingest)

**Endpoint**: `GET /health` (port 8000)

**Response**:
```json
{
  "status": "healthy",
  "service": "iot-ingest-service",
  "timestamp": "2025-11-25T14:30:00Z",
  "mqtt_connected": true,
  "database_connected": true
}
```

### Service Stats

**Endpoint**: `GET /api/stats`

**Response**:
```json
{
  "websocket_connections": 5,
  "service": "iot-backend-api",
  "version": "1.0.0",
  "timestamp": "2025-11-25T14:30:00Z"
}
```

---

## WebSocket Protocol

### Connection

Connect to WebSocket endpoint:
```javascript
const ws = new WebSocket('ws://localhost:8000/ws');
```

### Subscribe to Specific Device

```javascript
const ws = new WebSocket('ws://localhost:8000/ws/device1');
```

### Message Format

**Sensor Data Update**:
```json
{
  "type": "sensor_data",
  "device_id": "device1",
  "data": {
    "temperature": 25.5,
    "humidity": 60.0,
    "soil_moisture": 30.0,
    "ph_level": 7.0
  },
  "timestamp": "2025-11-25T14:30:00Z"
}
```

**Acknowledgment**:
```json
{
  "type": "ack",
  "message": "Connected to real-time feed"
}
```

### Example Client

```javascript
const ws = new WebSocket('ws://localhost:8000/ws');

ws.onopen = () => {
  console.log('Connected to WebSocket');
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  
  if (data.type === 'sensor_data') {
    console.log(`Device ${data.device_id}:`, data.data);
    // Update UI with new sensor data
  }
};

ws.onerror = (error) => {
  console.error('WebSocket error:', error);
};

ws.onclose = () => {
  console.log('WebSocket disconnected');
  // Implement reconnection logic
};
```

---

## MQTT Protocol

### Publishing Sensor Data

**Topic Format**: `/iot/{device_id}/sensor`

**Payload Format** (JSON):
```json
{
  "temperature": 25.5,
  "humidity": 60.0,
  "soil": 30.0,
  "ph": 7.0,
  "light": 1000.0,
  "pressure": 1013.25,
  "battery": 85.0
}
```

### Field Mapping

The system accepts flexible field names:
- `soil` or `soil_moisture`
- `ph` or `ph_level`
- `light` or `light_level`
- `battery` or `battery_level`

### Example with mosquitto_pub

```bash
mosquitto_pub -h localhost -t /iot/device1/sensor -m '{
  "temperature": 25.5,
  "humidity": 60,
  "soil": 30,
  "ph": 7.0
}'
```

### Example with Python (paho-mqtt)

```python
import paho.mqtt.client as mqtt
import json
import time

client = mqtt.Client()
client.connect("localhost", 1883, 60)

while True:
    payload = {
        "temperature": 25.5,
        "humidity": 60.0,
        "soil": 30.0,
        "ph": 7.0
    }
    
    client.publish("/iot/device1/sensor", json.dumps(payload))
    time.sleep(5)
```

### Example with ESP32 (Arduino)

```cpp
#include <WiFi.h>
#include <PubSubClient.h>
#include <ArduinoJson.h>

const char* mqtt_server = "192.168.1.100";
const char* device_id = "device1";

WiFiClient espClient;
PubSubClient client(espClient);

void publishSensorData() {
  StaticJsonDocument<200> doc;
  doc["temperature"] = 25.5;
  doc["humidity"] = 60.0;
  doc["soil"] = 30.0;
  doc["ph"] = 7.0;
  
  char buffer[256];
  serializeJson(doc, buffer);
  
  String topic = "/iot/" + String(device_id) + "/sensor";
  client.publish(topic.c_str(), buffer);
}
```

---

## Error Responses

### 400 Bad Request
```json
{
  "error": "Invalid request"
}
```

### 401 Unauthorized
```json
{
  "error": "Invalid or expired token"
}
```

### 404 Not Found
```json
{
  "error": "Device not found"
}
```

### 500 Internal Server Error
```json
{
  "error": "Failed to retrieve devices"
}
```

---

## Rate Limiting

Default rate limits:
- 100 requests per minute per IP
- WebSocket: 1000 max concurrent connections

---

## CORS

Default allowed origins:
- `http://localhost:3000`

Configure via `CORS_ORIGINS` environment variable.

---

## Best Practices

1. **Use WebSocket for Real-time Updates** - More efficient than polling
2. **Implement Exponential Backoff** - For reconnection attempts
3. **Cache Device List** - Reduce API calls
4. **Use Aggregates for Historical Data** - Faster queries for long time ranges
5. **Validate MQTT Payloads** - Ensure data quality
6. **Monitor Connection Health** - Implement health checks

---

## Support

For API issues or questions, please open an issue on GitHub.
