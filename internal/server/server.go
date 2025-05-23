package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"pigeon/internal/di"
	"pigeon/internal/log"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
)

// Server HTTP/gRPC服務器
type Server struct {
	container *di.Container
	httpSrv   *http.Server
	grpcSrv   *grpc.Server
	logger    log.Logger
}

// ServerOption 服務器配置選項
type ServerOption func(*Server)

// WithHTTPReadTimeout 設置 HTTP 讀取超時
func WithHTTPReadTimeout(timeout time.Duration) ServerOption {
	return func(s *Server) {
		s.httpSrv.ReadTimeout = timeout
	}
}

// WithHTTPWriteTimeout 設置 HTTP 寫入超時
func WithHTTPWriteTimeout(timeout time.Duration) ServerOption {
	return func(s *Server) {
		s.httpSrv.WriteTimeout = timeout
	}
}

// WithHTTPIdleTimeout 設置 HTTP 閒置超時
func WithHTTPIdleTimeout(timeout time.Duration) ServerOption {
	return func(s *Server) {
		s.httpSrv.IdleTimeout = timeout
	}
}

// New 創建服務器實例
func New(container *di.Container, opts ...ServerOption) *Server {
	s := &Server{
		container: container,
		logger:    container.GetLogger(),
	}

	// 設置默認配置
	s.httpSrv = &http.Server{
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 應用自定義配置
	for _, opt := range opts {
		opt(s)
	}

	return s
}

// RegisterHTTPRoutes 註冊HTTP路由
func (s *Server) RegisterHTTPRoutes(routes func(*gin.Engine)) {
	// 創建Gin引擎
	engine := gin.New()

	// 使用中間件
	engine.Use(gin.Recovery())
	engine.Use(gin.Logger())

	// 註冊路由
	routes(engine)

	// 設置HTTP服務器處理器
	s.httpSrv.Handler = engine
	s.httpSrv.Addr = fmt.Sprintf(":%s", s.container.GetConfig().Service.HTTPPort)
}

// RegisterGRPCServices 註冊gRPC服務
func (s *Server) RegisterGRPCServices(services func(*grpc.Server)) {
	// 創建gRPC服務器，添加 keepalive 配置
	s.grpcSrv = grpc.NewServer(
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             5 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle:     15 * time.Second,
			MaxConnectionAge:      30 * time.Second,
			MaxConnectionAgeGrace: 5 * time.Second,
			Time:                  5 * time.Second,
			Timeout:               1 * time.Second,
		}),
	)

	// 註冊服務
	services(s.grpcSrv)
}

// Start 啟動服務器
func (s *Server) Start() error {
	// 啟動HTTP服務器
	go func() {
		s.logger.Info("Starting HTTP server", log.Field(zap.String("addr", s.httpSrv.Addr)))
		if err := s.httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error("HTTP server error", log.Field(zap.Error(err)))
		}
	}()

	// 啟動gRPC服務器
	go func() {
		addr := fmt.Sprintf(":%s", s.container.GetConfig().Service.GRPCPort)
		lis, err := net.Listen("tcp", addr)
		if err != nil {
			s.logger.Error("Failed to listen", log.Field(zap.Error(err)))
			return
		}

		s.logger.Info("Starting gRPC server", log.Field(zap.String("addr", addr)))
		if err := s.grpcSrv.Serve(lis); err != nil {
			s.logger.Error("gRPC server error", log.Field(zap.Error(err)))
		}
	}()

	return nil
}

// Stop 停止服務器
func (s *Server) Stop(ctx context.Context) error {
	// 創建上下文
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// 關閉HTTP服務器
	if s.httpSrv != nil {
		s.logger.Info("Shutting down HTTP server")
		if err := s.httpSrv.Shutdown(ctx); err != nil {
			s.logger.Error("HTTP server shutdown error", zap.Error(err))
			return err
		}
	}

	// 關閉gRPC服務器
	if s.grpcSrv != nil {
		s.logger.Info("Shutting down gRPC server")
		s.grpcSrv.GracefulStop()
	}

	return nil
}
