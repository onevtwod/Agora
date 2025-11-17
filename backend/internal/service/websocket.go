package service

import (
	"encoding/json"
	"sync"
	"time"

	"agora/backend/internal/models"
	"agora/backend/internal/repository"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// WebSocketConnection represents a WebSocket connection
type WebSocketConnection struct {
	Conn     *websocket.Conn
	UserID   string
	Send     chan []byte
	Hub      *WebSocketHub
	LastPing time.Time
}

// UpdateLastPing updates the last ping time
func (c *WebSocketConnection) UpdateLastPing(t time.Time) {
	c.LastPing = t
}

// Close closes the connection
func (c *WebSocketConnection) Close() error {
	return c.Conn.Close()
}

// WebSocketHub manages WebSocket connections
type WebSocketHub struct {
	connections map[string]map[*WebSocketConnection]bool // userID -> connections
	broadcast   chan *NotificationMessage
	register    chan *WebSocketConnection
	unregister  chan *WebSocketConnection
	mu          sync.RWMutex
	logger      *zap.Logger
}

// Register sends a connection to the register channel
func (h *WebSocketHub) Register(conn *WebSocketConnection) {
	h.register <- conn
}

// Unregister sends a connection to the unregister channel
func (h *WebSocketHub) Unregister(conn *WebSocketConnection) {
	h.unregister <- conn
}

// NotificationMessage represents a notification message to send via WebSocket
type NotificationMessage struct {
	UserID string
	Data   []byte
}

// NewWebSocketHub creates a new WebSocket hub
func NewWebSocketHub(logger *zap.Logger) *WebSocketHub {
	return &WebSocketHub{
		connections: make(map[string]map[*WebSocketConnection]bool),
		broadcast:   make(chan *NotificationMessage, 256),
		register:    make(chan *WebSocketConnection),
		unregister:  make(chan *WebSocketConnection),
		logger:      logger,
	}
}

// Run starts the hub
func (h *WebSocketHub) Run() {
	for {
		select {
		case conn := <-h.register:
			h.mu.Lock()
			if h.connections[conn.UserID] == nil {
				h.connections[conn.UserID] = make(map[*WebSocketConnection]bool)
			}
			h.connections[conn.UserID][conn] = true
			h.mu.Unlock()
			h.logger.Info("WebSocket connection registered", zap.String("userID", conn.UserID))

		case conn := <-h.unregister:
			h.mu.Lock()
			if connections, ok := h.connections[conn.UserID]; ok {
				if _, exists := connections[conn]; exists {
					delete(connections, conn)
					close(conn.Send)
					if len(connections) == 0 {
						delete(h.connections, conn.UserID)
					}
				}
			}
			h.mu.Unlock()
			h.logger.Info("WebSocket connection unregistered", zap.String("userID", conn.UserID))

		case message := <-h.broadcast:
			h.mu.RLock()
			connections, ok := h.connections[message.UserID]
			if ok {
				for conn := range connections {
					select {
					case conn.Send <- message.Data:
					default:
						close(conn.Send)
						delete(connections, conn)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// BroadcastNotification broadcasts a notification to a user
func (h *WebSocketHub) BroadcastNotification(userID string, notification *models.Notification) error {
	data, err := json.Marshal(notification)
	if err != nil {
		return err
	}

	message := &NotificationMessage{
		UserID: userID,
		Data:   data,
	}

	select {
	case h.broadcast <- message:
		return nil
	default:
		return ErrWebSocketBufferFull
	}
}

// WebSocketService handles WebSocket connections for in-app notifications
type WebSocketService struct {
	hub        *WebSocketHub
	notifRepo  *repository.NotificationRepository
	logger     *zap.Logger
}

// NewWebSocketService creates a new WebSocket service
func NewWebSocketService(notifRepo *repository.NotificationRepository, logger *zap.Logger) *WebSocketService {
	hub := NewWebSocketHub(logger)
	service := &WebSocketService{
		hub:       hub,
		notifRepo: notifRepo,
		logger:    logger,
	}
	
	// Start hub in background
	go hub.Run()
	
	return service
}

// GetHub returns the WebSocket hub
func (s *WebSocketService) GetHub() *WebSocketHub {
	return s.hub
}

// SendNotification sends a notification via WebSocket
func (s *WebSocketService) SendNotification(userID string, notification *models.Notification) error {
	// Create in-app notification record
	inAppNotif := &models.Notification{
		UserID:  userID,
		Type:    notification.Type,
		Channel: models.NotificationChannelInApp,
		Title:   notification.Title,
		Message: notification.Message,
		Data:    notification.Data,
	}

	if err := s.notifRepo.Create(inAppNotif); err != nil {
		return err
	}

	// Broadcast via WebSocket
	return s.hub.BroadcastNotification(userID, inAppNotif)
}

// Errors
var (
	ErrWebSocketBufferFull = &WebSocketError{Message: "WebSocket buffer is full"}
)

// WebSocketError represents a WebSocket error
type WebSocketError struct {
	Message string
}

func (e *WebSocketError) Error() string {
	return e.Message
}

