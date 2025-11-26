"""
Database models using SQLAlchemy ORM
"""
from sqlalchemy import Column, String, DateTime, Boolean, DECIMAL, Text, ForeignKey, Integer
from sqlalchemy.dialects.postgresql import UUID, JSONB
from sqlalchemy.sql import func
from datetime import datetime
import uuid

from app.database import Base


class Device(Base):
    """Device model - represents IoT devices"""
    __tablename__ = "devices"

    id = Column(UUID(as_uuid=True), primary_key=True, default=uuid.uuid4)
    device_id = Column(String(50), unique=True, nullable=False, index=True)
    name = Column(String(100), nullable=False)
    description = Column(Text)
    location = Column(String(200))
    device_type = Column(String(50), default='sensor')
    status = Column(String(20), default='offline')
    last_seen = Column(DateTime(timezone=True))
    metadata = Column(JSONB)
    created_at = Column(DateTime(timezone=True), server_default=func.now())
    updated_at = Column(DateTime(timezone=True), server_default=func.now(), onupdate=func.now())


class SensorLog(Base):
    """Sensor log model - time-series sensor data"""
    __tablename__ = "sensor_logs"

    id = Column(UUID(as_uuid=True), default=uuid.uuid4)
    device_id = Column(UUID(as_uuid=True), ForeignKey('devices.id', ondelete='CASCADE'), primary_key=True)
    timestamp = Column(DateTime(timezone=True), primary_key=True, default=func.now())
    
    # Sensor readings
    temperature = Column(DECIMAL(5, 2))
    humidity = Column(DECIMAL(5, 2))
    soil_moisture = Column(DECIMAL(5, 2))
    ph_level = Column(DECIMAL(4, 2))
    light_level = Column(DECIMAL(10, 2))
    pressure = Column(DECIMAL(10, 2))
    battery_level = Column(DECIMAL(5, 2))
    
    # Raw data
    raw_data = Column(JSONB)


class User(Base):
    """User model - for authentication"""
    __tablename__ = "users"

    id = Column(UUID(as_uuid=True), primary_key=True, default=uuid.uuid4)
    username = Column(String(50), unique=True, nullable=False, index=True)
    email = Column(String(100), unique=True, nullable=False, index=True)
    password_hash = Column(String(255), nullable=False)
    full_name = Column(String(100))
    role = Column(String(20), default='user')
    is_active = Column(Boolean, default=True)
    created_at = Column(DateTime(timezone=True), server_default=func.now())
    updated_at = Column(DateTime(timezone=True), server_default=func.now(), onupdate=func.now())


class Alert(Base):
    """Alert model - system alerts and notifications"""
    __tablename__ = "alerts"

    id = Column(UUID(as_uuid=True), primary_key=True, default=uuid.uuid4)
    device_id = Column(UUID(as_uuid=True), ForeignKey('devices.id', ondelete='CASCADE'))
    alert_type = Column(String(50), nullable=False)
    severity = Column(String(20), default='info')
    message = Column(Text, nullable=False)
    is_acknowledged = Column(Boolean, default=False)
    acknowledged_at = Column(DateTime(timezone=True))
    acknowledged_by = Column(UUID(as_uuid=True), ForeignKey('users.id'))
    created_at = Column(DateTime(timezone=True), server_default=func.now())
