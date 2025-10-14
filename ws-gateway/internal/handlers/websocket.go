package handlers

import (
	"net/http"
	"time"

	"github.com/cryptostream/ws-gateway/internal/auth"
	"github.com/cryptostream/ws-gateway/internal/config"
	"github.com/cryptostream/ws-gateway/internal/hub"
	"github.com/cryptostream/ws-gateway/internal/metrics"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		// In production, implement proper CORS checking
		return true
	},
}

type WebSocketHandler struct {
	hub    *hub.Hub
	cfg    *config.Config
	logger *zap.Logger
}

func NewWebSocketHandler(hub *hub.Hub, cfg *config.Config, logger *zap.Logger) *WebSocketHandler {
	upgrader.ReadBufferSize = cfg.ReadBufferSize
	upgrader.WriteBufferSize = cfg.WriteBufferSize
	
	return &WebSocketHandler{
		hub:    hub,
		cfg:    cfg,
		logger: logger,
	}
}

func (h *WebSocketHandler) ServeWS(w http.ResponseWriter, r *http.Request) {
	// Extract symbol from query params
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		http.Error(w, "symbol parameter required", http.StatusBadRequest)
		return
	}

	// JWT authentication (optional)
	if h.cfg.RequireAuth {
		token := r.URL.Query().Get("token")
		if token == "" {
			token = r.Header.Get("Authorization")
		}
		
		if !auth.ValidateJWT(token, h.cfg.JWTSecret) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			metrics.RejectedConnections.WithLabelValues("auth_failed").Inc()
			return
		}
	}

	// Upgrade to WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error("WebSocket upgrade failed", zap.Error(err))
		metrics.RejectedConnections.WithLabelValues("upgrade_failed").Inc()
		return
	}

	// Generate a simple client ID (use UUID library in production)
	clientID := generateClientID()
	
	client := &hub.Client{
		ID:     clientID,
		Symbol: symbol,
		Send:   make(chan []byte, h.cfg.ChannelBuffer),
	}

	h.hub.Register(client)

	// Start read and write pumps
	go h.writePump(conn, client)
	go h.readPump(conn, client)

	h.logger.Info("WebSocket connection established",
		zap.String("client_id", clientID),
		zap.String("symbol", symbol),
		zap.String("remote_addr", r.RemoteAddr))
}

func (h *WebSocketHandler) readPump(conn *websocket.Conn, client *hub.Client) {
	defer func() {
		h.hub.Unregister(client)
		conn.Close()
	}()

	conn.SetReadLimit(h.cfg.MaxMessageSize)
	conn.SetReadDeadline(time.Now().Add(time.Duration(h.cfg.PongWait) * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(time.Duration(h.cfg.PongWait) * time.Second))
		return nil
	})

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				h.logger.Error("WebSocket read error",
					zap.String("client_id", client.ID),
					zap.Error(err))
			}
			break
		}

		// Handle client messages if needed (e.g., subscription changes)
		metrics.MessagesReceived.WithLabelValues(client.Symbol).Inc()
		h.logger.Debug("Received message from client",
			zap.String("client_id", client.ID),
			zap.ByteString("message", message))
	}
}

func (h *WebSocketHandler) writePump(conn *websocket.Conn, client *hub.Client) {
	ticker := time.NewTicker(time.Duration(h.cfg.PingPeriod) * time.Second)
	defer func() {
		ticker.Stop()
		conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			conn.SetWriteDeadline(time.Now().Add(time.Duration(h.cfg.WriteWait) * time.Second))
			if !ok {
				// Hub closed the channel
				conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := conn.NextWriter(websocket.TextMessage)
			if err != nil {
				h.logger.Error("Error getting writer",
					zap.String("client_id", client.ID),
					zap.Error(err))
				return
			}

			start := time.Now()
			w.Write(message)

			// Write any queued messages (batch optimization)
			n := len(client.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-client.Send)
			}

			if err := w.Close(); err != nil {
				h.logger.Error("Error closing writer",
					zap.String("client_id", client.ID),
					zap.Error(err))
				return
			}

			latency := time.Since(start).Seconds()
			metrics.WriteLatency.WithLabelValues(client.Symbol).Observe(latency)

		case <-ticker.C:
			conn.SetWriteDeadline(time.Now().Add(time.Duration(h.cfg.WriteWait) * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

