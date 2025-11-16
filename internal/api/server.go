package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"pc-monitor-agent/internal/collector"
	"pc-monitor-agent/internal/config"
	"pc-monitor-agent/internal/logger"
)

type Server struct {
	config    *config.Config
	collector *collector.Manager
	logger    logger.Logger
	router    *gin.Engine
	server    *http.Server
	upgrader  websocket.Upgrader
	clients   map[*websocket.Conn]bool
}

func NewServer(cfg *config.Config, collector *collector.Manager, log logger.Logger) *Server {
	gin.SetMode(gin.ReleaseMode)

	s := &Server{
		config:    cfg,
		collector: collector,
		logger:    log,
		router:    gin.New(),
		clients:   make(map[*websocket.Conn]bool),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for now
			},
		},
	}

	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	s.logger.Info("setupRoutes start")
	// Middleware
	s.router.Use(gin.Recovery())
	s.router.Use(s.loggingMiddleware())
	s.router.Use(s.corsMiddleware())

    // API routes
    api := s.router.Group("/api")
	{
		api.GET("/health", s.handleHealth)
		api.GET("/cpu", s.handleCPU)
		api.GET("/memory", s.handleMemory)
		api.GET("/disk", s.handleDisk)
		api.GET("/network", s.handleNetwork)
		api.GET("/gpu", s.handleGPU)
		api.GET("/fans", s.handleFans)
		api.GET("/pcie", s.handlePCIe)
		api.GET("/system", s.handleSystem)
		api.GET("/config", s.handleGetConfig)
		api.POST("/config", s.handleUpdateConfig)
		api.GET("/logs", s.handleLogs)

		// WebSocket endpoint
		api.GET("/ws", s.handleWebSocket)
    }
    
    if s.config.Web.Enabled {
        s.router.Static("/ui", s.config.Web.StaticPath)
    }

    // Metrics routes
    s.setupMetricsRoutes()
	s.logger.Info("setupRoutes done")
}

func (s *Server) Start() error {
	s.server = &http.Server{
		Addr:         fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port),
		Handler:      s.router,
		ReadTimeout:  s.config.Server.ReadTimeout,
		WriteTimeout: s.config.Server.WriteTimeout,
	}

	s.logger.Info("Starting API server", "host", s.config.Server.Host, "port", s.config.Server.Port)

	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("Shutting down API server")

	// Close all WebSocket connections
	for client := range s.clients {
		client.Close()
	}

	return s.server.Shutdown(ctx)
}

func (s *Server) loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		s.logger.Info("HTTP Request",
			"client_ip", clientIP,
			"method", method,
			"path", path,
			"status", statusCode,
			"latency", latency,
		)
	}
}

func (s *Server) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
	})
}

func (s *Server) handleCPU(c *gin.Context) {
	data, err := s.collector.GetData("cpu")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (s *Server) handleMemory(c *gin.Context) {
	data, err := s.collector.GetData("memory")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (s *Server) handleDisk(c *gin.Context) {
	data, err := s.collector.GetData("disk")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (s *Server) handleNetwork(c *gin.Context) {
	data, err := s.collector.GetData("network")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (s *Server) handleGPU(c *gin.Context) {
	data, err := s.collector.GetData("gpu")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (s *Server) handleFans(c *gin.Context) {
	data, err := s.collector.GetData("fans")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (s *Server) handlePCIe(c *gin.Context) {
	data, err := s.collector.GetData("pcie")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (s *Server) handleSystem(c *gin.Context) {
	data := s.collector.GetAllData()
	c.JSON(http.StatusOK, data)
}

func (s *Server) handleGetConfig(c *gin.Context) {
	c.JSON(http.StatusOK, s.config)
}

func (s *Server) handleUpdateConfig(c *gin.Context) {
	var newConfig config.Config
	if err := c.ShouldBindJSON(&newConfig); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update configuration (in a real implementation, you'd validate and apply changes)
	s.config = &newConfig

	c.JSON(http.StatusOK, gin.H{"message": "Configuration updated"})
}

func (s *Server) handleLogs(c *gin.Context) {
	// This would return recent log entries in a real implementation
	c.JSON(http.StatusOK, gin.H{
		"logs": []string{"Log system not yet implemented"},
	})
}

func (s *Server) handleWebSocket(c *gin.Context) {
	conn, err := s.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		s.logger.Error("WebSocket upgrade failed", "error", err)
		return
	}
	defer conn.Close()

	s.clients[conn] = true
	defer delete(s.clients, conn)

	// Send initial data
	data := s.collector.GetAllData()
	if err := conn.WriteJSON(data); err != nil {
		s.logger.Error("Failed to send initial WebSocket data", "error", err)
		return
	}

	// Keep connection alive and send updates
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			data := s.collector.GetAllData()
			if err := conn.WriteJSON(data); err != nil {
				s.logger.Error("Failed to send WebSocket data", "error", err)
				return
			}
		}
	}
}
