"""
Pydantic schemas for data validation
"""
from pydantic import BaseModel, Field, validator
from typing import Optional, Dict, Any
from datetime import datetime
from decimal import Decimal


class SensorDataPayload(BaseModel):
    """Schema for incoming MQTT sensor data"""
    temperature: Optional[float] = Field(None, ge=-50, le=100, description="Temperature in Celsius")
    humidity: Optional[float] = Field(None, ge=0, le=100, description="Humidity percentage")
    soil: Optional[float] = Field(None, ge=0, le=100, description="Soil moisture percentage")
    soil_moisture: Optional[float] = Field(None, ge=0, le=100, description="Soil moisture percentage (alternative)")
    ph: Optional[float] = Field(None, ge=0, le=14, description="pH level")
    ph_level: Optional[float] = Field(None, ge=0, le=14, description="pH level (alternative)")
    light: Optional[float] = Field(None, ge=0, description="Light level in lux")
    light_level: Optional[float] = Field(None, ge=0, description="Light level in lux (alternative)")
    pressure: Optional[float] = Field(None, ge=0, description="Pressure in hPa")
    battery: Optional[float] = Field(None, ge=0, le=100, description="Battery level percentage")
    battery_level: Optional[float] = Field(None, ge=0, le=100, description="Battery level percentage (alternative)")
    
    # Allow additional fields
    class Config:
        extra = "allow"
    
    def normalize(self) -> Dict[str, Any]:
        """Normalize field names to standard format"""
        data = {}
        
        # Temperature
        if self.temperature is not None:
            data['temperature'] = self.temperature
        
        # Humidity
        if self.humidity is not None:
            data['humidity'] = self.humidity
        
        # Soil moisture (handle both 'soil' and 'soil_moisture')
        if self.soil_moisture is not None:
            data['soil_moisture'] = self.soil_moisture
        elif self.soil is not None:
            data['soil_moisture'] = self.soil
        
        # pH level (handle both 'ph' and 'ph_level')
        if self.ph_level is not None:
            data['ph_level'] = self.ph_level
        elif self.ph is not None:
            data['ph_level'] = self.ph
        
        # Light level
        if self.light_level is not None:
            data['light_level'] = self.light_level
        elif self.light is not None:
            data['light_level'] = self.light
        
        # Pressure
        if self.pressure is not None:
            data['pressure'] = self.pressure
        
        # Battery level
        if self.battery_level is not None:
            data['battery_level'] = self.battery_level
        elif self.battery is not None:
            data['battery_level'] = self.battery
        
        return data


class DeviceStatus(BaseModel):
    """Schema for device status"""
    device_id: str
    name: str
    status: str
    last_seen: Optional[datetime]
    location: Optional[str]


class SensorReading(BaseModel):
    """Schema for sensor reading response"""
    device_id: str
    timestamp: datetime
    temperature: Optional[float]
    humidity: Optional[float]
    soil_moisture: Optional[float]
    ph_level: Optional[float]
    light_level: Optional[float]
    pressure: Optional[float]
    battery_level: Optional[float]
    
    class Config:
        from_attributes = True


class HealthCheck(BaseModel):
    """Schema for health check response"""
    status: str
    service: str
    timestamp: datetime
    mqtt_connected: bool
    database_connected: bool
