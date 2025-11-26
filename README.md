# 🌐 IoT Monitoring Dashboard

> **Modern, scalable IoT monitoring system with real-time data visualization**

A production-ready IoT monitoring dashboard built with a powerful three-tier architecture:
- **Python (FastAPI)** - MQTT data ingestion service
- **Golang** - High-performance backend API
- **Next.js** - Stunning real-time dashboard UI

![Architecture](https://img.shields.io/badge/Architecture-Microservices-blue)
![Python](https://img.shields.io/badge/Python-3.11-green)
![Go](https://img.shields.io/badge/Go-1.21-00ADD8)
![Next.js](https://img.shields.io/badge/Next.js-15-black)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-TimescaleDB-316192)

---

## 🚀 Features

### ✨ Core Capabilities
- **Real-time Monitoring** - WebSocket-based live updates
- **MQTT Integration** - Automatic device discovery and data ingestion
- **Time-Series Optimization** - TimescaleDB for efficient sensor data storage
- **Scalable Architecture** - Microservices design for horizontal scaling
- **Beautiful UI** - Modern, responsive dashboard with dark mode
- **RESTful API** - Comprehensive API for data access
- **Historical Analytics** - Hourly and daily aggregations

### 📊 Sensor Support
- Temperature
- Humidity
- Soil Moisture
- pH Level
- Light Level
- Pressure
- Battery Level

---

## 🏗️ Architecture

```
┌──────────┐     MQTT      ┌────────────────┐      HTTP/JSON      ┌───────────────┐
│  Device  │ ───────────▶  │ Python Ingest  │  ─────────────────▶ │   Go Backend  │
│ (ESP32)  │   sensor data │ (FastAPI + MQTT│   Rest API / gRPC   │ (API service) │
└──────────┘               │  consumer)     │                     └───────────────┘
                                  │                      ▲
                                  ▼                      │
                           ┌───────────────┐             │
                           │   Database    │◀────────────┘
                           │ (PostgreSQL)  │
                           └───────────────┘
                                  ▲
                                  │ Websocket / REST
                                  ▼
                           ┌────────────────┐
                           │   Next.js UI   │
                           │  Dashboard     │
                           └────────────────┘
```

---

## 📁 Project Structure

```
project-iot/
├── database/
│   └── init.sql                 # PostgreSQL schema with TimescaleDB
├── mqtt-broker/
│   └── mosquitto.conf           # MQTT broker configuration
├── ingest-python/               # FastAPI MQTT consumer
│   ├── app/
│   │   ├── mqtt/
│   │   │   └── mqtt_consumer.py
│   │   ├── models/
│   │   │   ├── models.py
│   │   │   └── schemas.py
│   │   ├── websocket/
│   │   │   └── manager.py
│   │   ├── database.py
│   │   └── main.py
│   ├── requirements.txt
│   └── Dockerfile
├── backend-go/                  # Golang API service
│   ├── cmd/api/
│   │   └── main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── database/
│   │   ├── handlers/
│   │   ├── middleware/
│   │   ├── models/
│   │   ├── repository/
│   │   └── websocket/
│   ├── go.mod
│   └── Dockerfile
├── dashboard-nextjs/            # Next.js dashboard
│   ├── app/
│   │   ├── devices/[id]/
│   │   ├── layout.tsx
│   │   ├── page.tsx
│   │   └── globals.css
│   ├── components/
│   │   └── RealtimeChart.tsx
│   ├── hooks/
│   │   └── useWebSocket.ts
│   └── package.json
├── docker-compose.yml
├── .env.example
└── README.md
```

---

## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- Node.js 20+ (for local development)
- Go 1.21+ (for local development)
- Python 3.11+ (for local development)

### 1. Clone and Setup

```bash
cd d:/Apps/project_iot

# Copy environment file
cp .env.example .env

# Edit .env with your settings (optional)
```

### 2. Start All Services

```bash
# Start the entire stack
docker-compose up -d

# View logs
docker-compose logs -f
```

### 3. Access the Dashboard

Open your browser to:
- **Dashboard**: http://localhost:3000
- **Go API**: http://localhost:8080
- **Python Ingest**: http://localhost:8000
- **MQTT Broker**: localhost:1883

### 4. Test with Sample Data

Publish a test message to MQTT:

```bash
# Install mosquitto-clients if needed
# Windows: choco install mosquitto
# Linux: sudo apt-get install mosquitto-clients

# Publish sensor data
mosquitto_pub -h localhost -t /iot/device1/sensor -m '{
  "temperature": 25.5,
  "humidity": 60,
  "soil": 30,
  "ph": 7.0
}'
```

You should see the data appear in the dashboard immediately!

---

## 🔧 Development

### Run Python Ingest Service Locally

```bash
cd ingest-python

# Create virtual environment
python -m venv venv
source venv/bin/activate  # Windows: venv\Scripts\activate

# Install dependencies
pip install -r requirements.txt

# Set environment variables
export DATABASE_URL="postgresql://iot_app:your_secure_password_here@localhost:5432/iot_monitoring"
export MQTT_BROKER_HOST="localhost"

# Run service
uvicorn app.main:app --reload --port 8000
```

### Run Golang Backend Locally

```bash
cd backend-go

# Download dependencies
go mod download

# Set environment variables
export DATABASE_URL="postgresql://iot_app:your_secure_password_here@localhost:5432/iot_monitoring"

# Run service
go run cmd/api/main.go
```

### Run Next.js Dashboard Locally

```bash
cd dashboard-nextjs

# Install dependencies
npm install

# Set environment variables
export NEXT_PUBLIC_API_URL="http://localhost:8080"
export NEXT_PUBLIC_WS_URL="ws://localhost:8000"

# Run development server
npm run dev
```

---

## 📡 API Documentation

### Device Endpoints

#### Get All Devices
```http
GET /api/devices
```

Response:
```json
{
  "devices": [
    {
      "id": "uuid",
      "device_id": "device1",
      "name": "Greenhouse Sensor 1",
      "status": "online",
      "location": "Greenhouse A",
      "last_seen": "2025-11-25T14:30:00Z"
    }
  ],
  "count": 1
}
```

#### Get Device by ID
```http
GET /api/devices/:id
```

#### Get Latest Reading
```http
GET /api/devices/:id/latest
```

Response:
```json
{
  "device_id": "uuid",
  "timestamp": "2025-11-25T14:30:00Z",
  "temperature": 25.5,
  "humidity": 60.0,
  "soil_moisture": 30.0,
  "ph_level": 7.0
}
```

#### Get Sensor Logs
```http
GET /api/devices/:id/logs?limit=100&start_time=2025-11-24T00:00:00Z&end_time=2025-11-25T00:00:00Z
```

#### Get Hourly Aggregates
```http
GET /api/devices/:id/hourly?start_time=2025-11-24T00:00:00Z
```

#### Get Daily Aggregates
```http
GET /api/devices/:id/daily?start_time=2025-11-01T00:00:00Z
```

### WebSocket

Connect to real-time updates:
```javascript
const ws = new WebSocket('ws://localhost:8000/ws');

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('Sensor update:', data);
};
```

---

## 🔐 Authentication

Default credentials (⚠️ **CHANGE IN PRODUCTION**):
- Username: `admin`
- Password: `admin123`

Login endpoint:
```http
POST /auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "admin123"
}
```

Response:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": { ... },
  "expires_at": "2025-11-26T14:30:00Z"
}
```

Use the token in subsequent requests:
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

---

## 🗄️ Database Schema

### Tables

#### `devices`
- Device registry with status tracking
- Automatic `last_seen` updates

#### `sensor_logs`
- Time-series sensor data (TimescaleDB hypertable)
- Automatic partitioning by time
- 30-day retention policy

#### `sensor_logs_hourly` / `sensor_logs_daily`
- Continuous aggregates for performance
- Auto-refreshing materialized views

#### `users`
- Authentication and authorization

#### `alerts`
- System alerts and notifications

---

## 🎨 Dashboard Features

### Home Page
- Real-time device status overview
- Total devices, online/offline counts
- Device grid with status indicators
- Auto-refresh every 5 seconds

### Device Detail Page
- Real-time sensor readings
- Historical charts with smooth animations
- WebSocket live updates
- Responsive design

### Design Highlights
- **Dark Mode** - Premium dark theme by default
- **Glassmorphism** - Modern glass effects
- **Gradient Animations** - Smooth color transitions
- **Micro-animations** - Hover effects and transitions
- **Responsive** - Mobile, tablet, desktop support

---

## 🔧 Configuration

### Environment Variables

See `.env.example` for all available options:

```bash
# Database
DATABASE_URL=postgresql://iot_app:password@postgres:5432/iot_monitoring

# MQTT
MQTT_BROKER_HOST=mosquitto
MQTT_BROKER_PORT=1883

# Services
PYTHON_SERVICE_PORT=8000
GO_SERVICE_PORT=8080

# JWT
JWT_SECRET=your_secret_key
JWT_EXPIRATION_HOURS=24

# CORS
CORS_ORIGINS=http://localhost:3000
```

---

## 📊 Performance

### Optimizations
- **TimescaleDB** - Optimized time-series queries
- **Connection Pooling** - Efficient database connections
- **Continuous Aggregates** - Pre-computed hourly/daily stats
- **WebSocket** - Real-time updates without polling
- **Indexes** - Optimized query performance

### Scalability
- **Horizontal Scaling** - Add more service instances
- **Database Partitioning** - Automatic time-based partitioning
- **Microservices** - Independent scaling per component
- **Load Balancing** - Ready for reverse proxy

---

## 🧪 Testing

### Test MQTT Ingestion

```bash
# Publish multiple messages
for i in {1..10}; do
  mosquitto_pub -h localhost -t /iot/device1/sensor -m "{
    \"temperature\": $((20 + RANDOM % 10)),
    \"humidity\": $((50 + RANDOM % 30)),
    \"soil\": $((20 + RANDOM % 40)),
    \"ph\": 7.0
  }"
  sleep 1
done
```

### Test API

```bash
# Health check
curl http://localhost:8080/health

# Get devices
curl http://localhost:8080/api/devices

# Get latest reading
curl http://localhost:8080/api/devices/device1/latest
```

---

## 🚀 Production Deployment

### Security Checklist
- [ ] Change default admin password
- [ ] Update JWT secret
- [ ] Configure CORS origins
- [ ] Enable HTTPS
- [ ] Set up firewall rules
- [ ] Configure MQTT authentication
- [ ] Review database permissions

### Recommended Setup
- Use managed PostgreSQL (AWS RDS, Google Cloud SQL)
- Deploy services to Kubernetes or Docker Swarm
- Use NGINX as reverse proxy
- Enable SSL/TLS
- Set up monitoring (Prometheus, Grafana)
- Configure backups

---

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

---

## 📝 License

MIT License - feel free to use this project for your IoT applications!

---

## 🙏 Acknowledgments

Built with:
- [FastAPI](https://fastapi.tiangolo.com/) - Modern Python web framework
- [Gin](https://gin-gonic.com/) - High-performance Go web framework
- [Next.js](https://nextjs.org/) - React framework
- [TimescaleDB](https://www.timescale.com/) - Time-series database
- [Mosquitto](https://mosquitto.org/) - MQTT broker
- [Recharts](https://recharts.org/) - React charting library

---

## 📧 Support

For issues and questions, please open an issue on GitHub.

**Happy Monitoring! 🎉**
