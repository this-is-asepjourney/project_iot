package websocket

import (
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

// Client represents a WebSocket client
type Client struct {
	ID       string
	Conn     *websocket.Conn
	Send     chan []byte
	DeviceID string // Optional: for device-specific subscriptions
}

// Hub maintains active WebSocket connections
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Clients subscribed to specific devices
	deviceSubscriptions map[string]map[*Client]bool

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Broadcast messages to all clients
	broadcast chan []byte

	// Broadcast to specific device subscribers
	deviceBroadcast chan *DeviceMessage

	// Mutex for thread-safe operations
	mu sync.RWMutex
}

// DeviceMessage represents a message for specific device subscribers
type DeviceMessage struct {
	DeviceID string
	Message  []byte
}

// NewHub creates a new WebSocket hub
func NewHub() *Hub {
	return &Hub{
		clients:             make(map[*Client]bool),
		deviceSubscriptions: make(map[string]map[*Client]bool),
		register:            make(chan *Client),
		unregister:          make(chan *Client),
		broadcast:           make(chan []byte),
		deviceBroadcast:     make(chan *DeviceMessage),
	}
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			
			// Subscribe to device if specified
			if client.DeviceID != "" {
				if h.deviceSubscriptions[client.DeviceID] == nil {
					h.deviceSubscriptions[client.DeviceID] = make(map[*Client]bool)
				}
				h.deviceSubscriptions[client.DeviceID][client] = true
			}
			h.mu.Unlock()
			
			log.Printf("Client %s connected. Total clients: %d", client.ID, len(h.clients))

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
				
				// Remove from device subscriptions
				if client.DeviceID != "" {
					if subs, ok := h.deviceSubscriptions[client.DeviceID]; ok {
						delete(subs, client)
						if len(subs) == 0 {
							delete(h.deviceSubscriptions, client.DeviceID)
						}
					}
				}
			}
			h.mu.Unlock()
			
			log.Printf("Client %s disconnected. Total clients: %d", client.ID, len(h.clients))

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()

		case deviceMsg := <-h.deviceBroadcast:
			h.mu.RLock()
			if subscribers, ok := h.deviceSubscriptions[deviceMsg.DeviceID]; ok {
				for client := range subscribers {
					select {
					case client.Send <- deviceMsg.Message:
					default:
						close(client.Send)
						delete(h.clients, client)
						delete(subscribers, client)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// Register registers a new client
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// Unregister unregisters a client
func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

// Broadcast sends a message to all clients
func (h *Hub) Broadcast(message []byte) {
	h.broadcast <- message
}

// BroadcastToDevice sends a message to device-specific subscribers
func (h *Hub) BroadcastToDevice(deviceID string, message []byte) {
	h.deviceBroadcast <- &DeviceMessage{
		DeviceID: deviceID,
		Message:  message,
	}
}

// GetClientCount returns the number of connected clients
func (h *Hub) GetClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// ReadPump pumps messages from the WebSocket connection to the hub
func (c *Client) ReadPump(hub *Hub) {
	defer func() {
		hub.Unregister(c)
		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}
		
		// Handle incoming messages if needed
		log.Printf("Received message from client %s: %s", c.ID, message)
	}
}

// WritePump pumps messages from the hub to the WebSocket connection
func (c *Client) WritePump() {
	defer func() {
		c.Conn.Close()
	}()

	for message := range c.Send {
		err := c.Conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Printf("Error writing to WebSocket: %v", err)
			return
		}
	}
}
