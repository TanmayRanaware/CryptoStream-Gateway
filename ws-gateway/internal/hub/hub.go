package hub

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/cryptostream/ws-gateway/internal/config"
	"github.com/cryptostream/ws-gateway/internal/metrics"
	redisClient "github.com/cryptostream/ws-gateway/internal/redis"
	"go.uber.org/zap"
)

type Client struct {
	ID      string
	Symbol  string
	Send    chan []byte
	hub     *Hub
	closeCh chan struct{}
}

type Hub struct {
	clients      map[*Client]bool
	symbols      map[string]map[*Client]bool // symbol -> clients
	register     chan *Client
	unregister   chan *Client
	broadcast    chan *Message
	redis        *redisClient.Client
	logger       *zap.Logger
	cfg          *config.Config
	shutdown     chan struct{}
	wg           sync.WaitGroup
	mu           sync.RWMutex
	subManagers  map[string]*SubscriptionManager
}

type Message struct {
	Symbol  string
	Payload []byte
}

type SubscriptionManager struct {
	symbol      string
	clients     map[*Client]bool
	hub         *Hub
	cancel      context.CancelFunc
	mu          sync.RWMutex
}

func NewHub(redis *redisClient.Client, logger *zap.Logger, cfg *config.Config) *Hub {
	return &Hub{
		clients:     make(map[*Client]bool),
		symbols:     make(map[string]map[*Client]bool),
		register:    make(chan *Client, 256),
		unregister:  make(chan *Client, 256),
		broadcast:   make(chan *Message, 10000),
		redis:       redis,
		logger:      logger,
		cfg:         cfg,
		shutdown:    make(chan struct{}),
		subManagers: make(map[string]*SubscriptionManager),
	}
}

func (h *Hub) Run() {
	defer h.wg.Done()
	h.wg.Add(1)

	for {
		select {
		case client := <-h.register:
			h.registerClient(client)
		case client := <-h.unregister:
			h.unregisterClient(client)
		case message := <-h.broadcast:
			h.broadcastToSymbol(message)
		case <-h.shutdown:
			h.logger.Info("Hub shutting down")
			return
		}
	}
}

func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Check max clients limit
	if len(h.clients) >= h.cfg.MaxClients {
		h.logger.Warn("Max clients reached, rejecting new connection",
			zap.String("client_id", client.ID))
		close(client.Send)
		return
	}

	h.clients[client] = true
	
	// Add to symbol group
	if _, ok := h.symbols[client.Symbol]; !ok {
		h.symbols[client.Symbol] = make(map[*Client]bool)
		// Start Redis subscription for this symbol
		h.startSymbolSubscription(client.Symbol)
	}
	h.symbols[client.Symbol][client] = true

	metrics.ActiveConnections.Inc()
	metrics.ConnectionsBySymbol.WithLabelValues(client.Symbol).Inc()

	h.logger.Info("Client registered",
		zap.String("client_id", client.ID),
		zap.String("symbol", client.Symbol),
		zap.Int("total_clients", len(h.clients)))
}

func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		
		// Remove from symbol group
		if clients, ok := h.symbols[client.Symbol]; ok {
			delete(clients, client)
			if len(clients) == 0 {
				delete(h.symbols, client.Symbol)
				// Stop Redis subscription if no more clients for this symbol
				h.stopSymbolSubscription(client.Symbol)
			}
		}

		close(client.Send)
		metrics.ActiveConnections.Dec()
		metrics.ConnectionsBySymbol.WithLabelValues(client.Symbol).Dec()

		h.logger.Info("Client unregistered",
			zap.String("client_id", client.ID),
			zap.String("symbol", client.Symbol))
	}
}

func (h *Hub) startSymbolSubscription(symbol string) {
	h.logger.Info("Starting Redis subscription", zap.String("symbol", symbol))
	
	ctx, cancel := context.WithCancel(context.Background())
	
	subMgr := &SubscriptionManager{
		symbol:  symbol,
		clients: make(map[*Client]bool),
		hub:     h,
		cancel:  cancel,
	}
	h.subManagers[symbol] = subMgr

	h.wg.Add(1)
	go func() {
		defer h.wg.Done()
		channel := "stream:" + symbol
		
		if err := h.redis.Subscribe(ctx, channel, func(payload []byte) {
			start := time.Now()
			
			h.mu.RLock()
			clients := h.symbols[symbol]
			count := len(clients)
			h.mu.RUnlock()

			if count == 0 {
				return
			}

			// Broadcast to all clients for this symbol
			for client := range clients {
				select {
				case client.Send <- payload:
					metrics.MessagesSent.WithLabelValues(symbol).Inc()
				default:
					// Channel full, client too slow
					metrics.DroppedMessages.WithLabelValues(symbol, "buffer_full").Inc()
					h.logger.Warn("Client buffer full, dropping message",
						zap.String("client_id", client.ID),
						zap.String("symbol", symbol))
				}
			}

			latency := time.Since(start).Seconds()
			metrics.BroadcastLatency.WithLabelValues(symbol).Observe(latency)
		}); err != nil {
			h.logger.Error("Redis subscription error",
				zap.String("symbol", symbol),
				zap.Error(err))
		}
	}()
}

func (h *Hub) stopSymbolSubscription(symbol string) {
	if subMgr, ok := h.subManagers[symbol]; ok {
		subMgr.cancel()
		delete(h.subManagers, symbol)
		h.logger.Info("Stopped Redis subscription", zap.String("symbol", symbol))
	}
}

func (h *Hub) broadcastToSymbol(message *Message) {
	h.mu.RLock()
	clients := h.symbols[message.Symbol]
	h.mu.RUnlock()

	for client := range clients {
		select {
		case client.Send <- message.Payload:
			metrics.MessagesSent.WithLabelValues(message.Symbol).Inc()
		default:
			metrics.DroppedMessages.WithLabelValues(message.Symbol, "buffer_full").Inc()
		}
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) Broadcast(symbol string, data interface{}) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}

	h.broadcast <- &Message{
		Symbol:  symbol,
		Payload: payload,
	}
	return nil
}

func (h *Hub) Shutdown() {
	close(h.shutdown)
	
	// Cancel all subscriptions
	h.mu.Lock()
	for _, subMgr := range h.subManagers {
		subMgr.cancel()
	}
	h.mu.Unlock()

	h.wg.Wait()
	h.logger.Info("Hub shutdown complete")
}

func (h *Hub) GetStats() map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	symbolCounts := make(map[string]int)
	for symbol, clients := range h.symbols {
		symbolCounts[symbol] = len(clients)
	}

	return map[string]interface{}{
		"total_clients": len(h.clients),
		"symbols":       symbolCounts,
	}
}

