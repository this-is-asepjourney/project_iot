"""
FastAPI Main Application
Python Ingest Service for IoT Monitoring Dashboard
"""
from fastapi import FastAPI, WebSocket, WebSocketDisconnect, Depends, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from contextlib import asynccontextmanager
import logging
import os
from datetime import datetime
from typing import List

from app.mqtt.mqtt_consumer import MQTTConsumer
from app.websocket.manager import manager, broadcast_sensor_data
from app.database import get_db, engine
from app.models.models import Device, SensorLog, Base
from app.models.schemas import HealthCheck, DeviceStatus, SensorReading
from sqlalchemy.orm import Session
from sqlalchemy import desc

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)

# Global MQTT consumer instance
mqtt_consumer: MQTTConsumer = None


@asynccontextmanager
async def lifespan(app: FastAPI):
    """Application lifespan manager"""
    global mqtt_consumer
    
    # Startup
    logger.info("Starting IoT Ingest Service")
    
    # Create database tables
    Base.metadata.create_all(bind=engine)
    logger.info("Database tables created/verified")
    
    # Initialize MQTT consumer
    broker_host = os.getenv("MQTT_BROKER_HOST", "localhost")
    broker_port = int(os.getenv("MQTT_BROKER_PORT", "1883"))
    topic_prefix = os.getenv("MQTT_TOPIC_PREFIX", "/iot")
    username = os.getenv("MQTT_USERNAME", None)
    password = os.getenv("MQTT_PASSWORD", None)
    
    mqtt_consumer = MQTTConsumer(
        broker_host=broker_host,
        broker_port=broker_port,
        topic_prefix=topic_prefix,
        username=username if username else None,
        password=password if password else None,
        on_message_callback=broadcast_sensor_data
    )
    
    try:
        mqtt_consumer.connect()
        mqtt_consumer.start()
        logger.info("MQTT consumer started successfully")
    except Exception as e:
        logger.error(f"Failed to start MQTT consumer: {e}")
    
    yield
    
    # Shutdown
    logger.info("Shutting down IoT Ingest Service")
    if mqtt_consumer:
        mqtt_consumer.stop()
    logger.info("MQTT consumer stopped")


# Create FastAPI app
app = FastAPI(
    title="IoT Ingest Service",
    description="MQTT data ingestion service for IoT monitoring dashboard",
    version="1.0.0",
    lifespan=lifespan
)

# CORS middleware
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],  # Configure appropriately for production
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)


# ============================================
# Health Check Endpoints
# ============================================

@app.get("/", tags=["Health"])
async def root():
    """Root endpoint"""
    return {
        "service": "IoT Ingest Service",
        "status": "running",
        "version": "1.0.0"
    }


@app.get("/health", response_model=HealthCheck, tags=["Health"])
async def health_check(db: Session = Depends(get_db)):
    """Health check endpoint"""
    # Check database connection
    db_connected = False
    try:
        db.execute("SELECT 1")
        db_connected = True
    except Exception as e:
        logger.error(f"Database health check failed: {e}")
    
    # Check MQTT connection
    mqtt_connected = mqtt_consumer.is_connected if mqtt_consumer else False
    
    status = "healthy" if (db_connected and mqtt_connected) else "degraded"
    
    return HealthCheck(
        status=status,
        service="iot-ingest-service",
        timestamp=datetime.utcnow(),
        mqtt_connected=mqtt_connected,
        database_connected=db_connected
    )


# ============================================
# Device Endpoints
# ============================================

@app.get("/devices", response_model=List[DeviceStatus], tags=["Devices"])
async def get_devices(db: Session = Depends(get_db)):
    """Get all devices"""
    devices = db.query(Device).all()
    return [
        DeviceStatus(
            device_id=device.device_id,
            name=device.name,
            status=device.status,
            last_seen=device.last_seen,
            location=device.location
        )
        for device in devices
    ]


@app.get("/devices/{device_id}/latest", response_model=SensorReading, tags=["Devices"])
async def get_latest_reading(device_id: str, db: Session = Depends(get_db)):
    """Get latest sensor reading for a device"""
    # Get device
    device = db.query(Device).filter(Device.device_id == device_id).first()
    if not device:
        raise HTTPException(status_code=404, detail="Device not found")
    
    # Get latest sensor log
    sensor_log = db.query(SensorLog).filter(
        SensorLog.device_id == device.id
    ).order_by(desc(SensorLog.timestamp)).first()
    
    if not sensor_log:
        raise HTTPException(status_code=404, detail="No sensor data found")
    
    return SensorReading(
        device_id=device.device_id,
        timestamp=sensor_log.timestamp,
        temperature=float(sensor_log.temperature) if sensor_log.temperature else None,
        humidity=float(sensor_log.humidity) if sensor_log.humidity else None,
        soil_moisture=float(sensor_log.soil_moisture) if sensor_log.soil_moisture else None,
        ph_level=float(sensor_log.ph_level) if sensor_log.ph_level else None,
        light_level=float(sensor_log.light_level) if sensor_log.light_level else None,
        pressure=float(sensor_log.pressure) if sensor_log.pressure else None,
        battery_level=float(sensor_log.battery_level) if sensor_log.battery_level else None
    )


# ============================================
# WebSocket Endpoints
# ============================================

@app.websocket("/ws")
async def websocket_endpoint(websocket: WebSocket):
    """WebSocket endpoint for real-time updates (all devices)"""
    await manager.connect(websocket)
    try:
        while True:
            # Keep connection alive and receive messages
            data = await websocket.receive_text()
            # Echo back or handle client messages if needed
            await manager.send_personal_message(
                {"type": "ack", "message": "Connected to real-time feed"},
                websocket
            )
    except WebSocketDisconnect:
        manager.disconnect(websocket)
        logger.info("WebSocket client disconnected")


@app.websocket("/ws/{device_id}")
async def websocket_device_endpoint(websocket: WebSocket, device_id: str):
    """WebSocket endpoint for specific device updates"""
    await manager.connect(websocket, device_id=device_id)
    try:
        while True:
            # Keep connection alive
            data = await websocket.receive_text()
            await manager.send_personal_message(
                {"type": "ack", "message": f"Connected to device {device_id} feed"},
                websocket
            )
    except WebSocketDisconnect:
        manager.disconnect(websocket)
        logger.info(f"WebSocket client disconnected from device {device_id}")


# ============================================
# Stats Endpoint
# ============================================

@app.get("/stats", tags=["Stats"])
async def get_stats():
    """Get service statistics"""
    return {
        "mqtt_connected": mqtt_consumer.is_connected if mqtt_consumer else False,
        "websocket_connections": manager.get_connection_count(),
        "service_uptime": "running"
    }


if __name__ == "__main__":
    import uvicorn
    port = int(os.getenv("SERVICE_PORT", "8000"))
    uvicorn.run(app, host="0.0.0.0", port=port)
