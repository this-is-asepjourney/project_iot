"""
MQTT Consumer for IoT sensor data
Subscribes to MQTT topics and processes incoming sensor data
"""
import paho.mqtt.client as mqtt
import json
import logging
from typing import Callable, Optional
from datetime import datetime
import os

from app.models.schemas import SensorDataPayload
from app.models.models import Device, SensorLog
from app.database import SessionLocal
from sqlalchemy import update

logger = logging.getLogger(__name__)


class MQTTConsumer:
    """MQTT Consumer class for handling sensor data"""
    
    def __init__(
        self,
        broker_host: str,
        broker_port: int = 1883,
        topic_prefix: str = "/iot",
        username: Optional[str] = None,
        password: Optional[str] = None,
        on_message_callback: Optional[Callable] = None
    ):
        self.broker_host = broker_host
        self.broker_port = broker_port
        self.topic_prefix = topic_prefix
        self.username = username
        self.password = password
        self.on_message_callback = on_message_callback
        
        # MQTT Client
        self.client = mqtt.Client(client_id="iot-ingest-service", clean_session=True)
        self.client.on_connect = self._on_connect
        self.client.on_message = self._on_message
        self.client.on_disconnect = self._on_disconnect
        
        # Set credentials if provided
        if username and password:
            self.client.username_pw_set(username, password)
        
        self.is_connected = False
    
    def _on_connect(self, client, userdata, flags, rc):
        """Callback when connected to MQTT broker"""
        if rc == 0:
            logger.info(f"Connected to MQTT broker at {self.broker_host}:{self.broker_port}")
            self.is_connected = True
            
            # Subscribe to all device topics
            topic = f"{self.topic_prefix}/+/sensor"
            client.subscribe(topic)
            logger.info(f"Subscribed to topic: {topic}")
        else:
            logger.error(f"Failed to connect to MQTT broker. Return code: {rc}")
            self.is_connected = False
    
    def _on_disconnect(self, client, userdata, rc):
        """Callback when disconnected from MQTT broker"""
        logger.warning(f"Disconnected from MQTT broker. Return code: {rc}")
        self.is_connected = False
    
    def _on_message(self, client, userdata, msg):
        """Callback when message received from MQTT broker"""
        try:
            # Parse topic to extract device_id
            # Expected format: /iot/{device_id}/sensor
            topic_parts = msg.topic.split('/')
            if len(topic_parts) < 3:
                logger.warning(f"Invalid topic format: {msg.topic}")
                return
            
            device_id = topic_parts[-2]  # Get device_id from topic
            
            # Parse payload
            payload = json.loads(msg.payload.decode('utf-8'))
            logger.info(f"Received message from {device_id}: {payload}")
            
            # Validate and normalize data
            sensor_data = SensorDataPayload(**payload)
            normalized_data = sensor_data.normalize()
            
            # Store in database
            self._store_sensor_data(device_id, normalized_data, payload)
            
            # Call custom callback if provided
            if self.on_message_callback:
                self.on_message_callback(device_id, normalized_data)
            
        except json.JSONDecodeError as e:
            logger.error(f"Failed to parse JSON payload: {e}")
        except Exception as e:
            logger.error(f"Error processing message: {e}", exc_info=True)
    
    def _store_sensor_data(self, device_id: str, normalized_data: dict, raw_payload: dict):
        """Store sensor data in database"""
        db = SessionLocal()
        try:
            # Get or create device
            device = db.query(Device).filter(Device.device_id == device_id).first()
            
            if not device:
                # Create new device
                logger.info(f"Creating new device: {device_id}")
                device = Device(
                    device_id=device_id,
                    name=f"Device {device_id}",
                    description=f"Auto-created device from MQTT",
                    status='online',
                    last_seen=datetime.utcnow()
                )
                db.add(device)
                db.commit()
                db.refresh(device)
            else:
                # Update device status and last_seen
                device.status = 'online'
                device.last_seen = datetime.utcnow()
                db.commit()
            
            # Create sensor log entry
            sensor_log = SensorLog(
                device_id=device.id,
                timestamp=datetime.utcnow(),
                temperature=normalized_data.get('temperature'),
                humidity=normalized_data.get('humidity'),
                soil_moisture=normalized_data.get('soil_moisture'),
                ph_level=normalized_data.get('ph_level'),
                light_level=normalized_data.get('light_level'),
                pressure=normalized_data.get('pressure'),
                battery_level=normalized_data.get('battery_level'),
                raw_data=raw_payload
            )
            db.add(sensor_log)
            db.commit()
            
            logger.info(f"Stored sensor data for device {device_id}")
            
        except Exception as e:
            logger.error(f"Database error: {e}", exc_info=True)
            db.rollback()
        finally:
            db.close()
    
    def connect(self):
        """Connect to MQTT broker"""
        try:
            logger.info(f"Connecting to MQTT broker at {self.broker_host}:{self.broker_port}")
            self.client.connect(self.broker_host, self.broker_port, keepalive=60)
        except Exception as e:
            logger.error(f"Failed to connect to MQTT broker: {e}")
            raise
    
    def start(self):
        """Start MQTT client loop"""
        logger.info("Starting MQTT consumer loop")
        self.client.loop_start()
    
    def stop(self):
        """Stop MQTT client loop"""
        logger.info("Stopping MQTT consumer loop")
        self.client.loop_stop()
        self.client.disconnect()
    
    def publish(self, topic: str, payload: dict):
        """Publish message to MQTT broker (for testing)"""
        try:
            message = json.dumps(payload)
            self.client.publish(topic, message)
            logger.info(f"Published message to {topic}: {payload}")
        except Exception as e:
            logger.error(f"Failed to publish message: {e}")
