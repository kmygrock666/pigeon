package autoload

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"pigeon/internal/api/routes"
	"pigeon/internal/config"
	"pigeon/internal/di"
	"pigeon/internal/handler"
	httpservice "pigeon/internal/service/http_service"
	telegramservice "pigeon/internal/service/telegram_service"
	"pigeon/internal/service/telegram_service/service"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type loader struct {
	loadBefore    func()
	loadCompleted func()
}

// SetLoadBefore autoload 執行前，要先做的動作
func (l *loader) SetLoadBefore(fn func()) {
	l.loadBefore = fn
}

// SetLoadCompleted autoload 執行完以後，要做的動作
func (l *loader) SetLoadCompleted(fn func()) {
	l.loadCompleted = fn
}

var (
	Loader = loader{
		loadBefore:    func() {},
		loadCompleted: func() {},
	}
)

func AutoLoader() {
	// 執行載入定檔前，要做的事情
	Loader.loadBefore()
	// 加載配置
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		panic(err)
	}

	// 創建依賴注入容器
	container, err := di.New(cfg)
	if err != nil {
		panic(err)
	}
	defer container.Close()

	// 創建 Gin 引擎
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	// 將容器注入到每個請求的 context 中
	router.Use(func(c *gin.Context) {
		ctx := di.WithContainer(c.Request.Context(), container)
		c.Request = c.Request.WithContext(ctx)
		c.Set("container", container)
		c.Next()
	})

	// 註冊 API v1 路由
	api := router.Group("/api/v1")
	routes.RegisterRoutes(api)

	// 啟動 HTTP 服務器
	server := &http.Server{
		Addr:    ":" + string(cfg.Service.HTTPPort),
		Handler: router,
	}

	// 註冊 grpc client
	if cfg.Grpc != nil {
		grpcClient, err := initGrpcClient(cfg.Grpc)
		if err != nil {
			panic(err)
		}

		for name, client := range grpcClient {
			container.AddGrpc(name, client)
		}
	}

	// 註冊 http client
	if cfg.HttpClient != nil {
		httpClient, err := initHTTPClient(cfg.HttpClient)
		if err != nil {
			panic(err)
		}

		for name, client := range httpClient {
			container.AddHttpClient(name, client)
		}
	}

	// 註冊 telegram bot
	if cfg.TelegramBots != nil {
		telegramBots, err := InitTelegramBot(cfg.TelegramBots)
		if err != nil {
			panic(err)
		}

		container.AddService(di.TelegramBots, telegramBots)
	}

	ctx := waitShutdown(func() {})
	// 印出設定檔
	fmt.Println(cfg)
	// 執行載入完設定檔之後，要做的事情
	Loader.loadCompleted()

	// 設置關閉超時
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	// 執行背景任務
	go handler.Background(ctx)

	// 優雅關閉
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()

	// 等待中斷信號
	<-ctx.Done()
	if err := server.Shutdown(ctx); err != nil {
		panic(err)
	}

	countdownTime := 5
	for t := countdownTime; t > 0; t-- {
		container.GetLogger().Info(fmt.Sprintf("%d秒後退出", t))
		time.Sleep(time.Second * 1)
	}
}

// 使用外部帶入ctx andd cancel
func waitShutdown(callback func()) context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	c := make(chan os.Signal, 1)

	go func() {
		signal.Notify(c, syscall.SIGHUP, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM)

		defer signal.Stop(c)

		<-c
		fmt.Println("[notice] get cancel signal")
		cancel()
		callback()
	}()

	return ctx
}

// initGrpcClient 註冊 grpc client
func initGrpcClient(client map[string]config.GrpcConfig) (ret map[string]*grpc.ClientConn, err error) {
	ret = make(map[string]*grpc.ClientConn)
	for name, v := range client {
		conn, err := grpc.Dial(v.Host+":"+strconv.Itoa(v.Port), grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			return ret, err
		}

		ret[name] = conn
	}

	return
}

func initHTTPClient(httpSettings map[string]config.HttpClientConfig) (map[string]*httpservice.HttpClientWrapper, error) {
	httpClient := make(map[string]*httpservice.HttpClientWrapper)
	for key, v := range httpSettings {
		https := "http"
		if v.HTTPS {
			https = "https"
		}

		httpClient[key] = httpservice.NewHttpClientWrapper(context.Background(), key, v.Host, v.IP, time.Duration(v.TimeOut)*time.Second, https, v.Log)
	}
	return httpClient, nil
}

func InitTelegramBot(botSettings map[string]config.TelegramBotConfig) (map[string]*telegramservice.TelegramBot, error) {
	telegramBot := make(map[string]*telegramservice.TelegramBot)
	service := service.NewService()
	handler := telegramservice.NewHandler(service)
	for name, v := range botSettings {
		bot, err := telegramservice.NewTelegramBot(name, v.Token, v.ChatID, handler)
		if err != nil {
			return nil, err
		}
		telegramBot[name] = bot
	}
	return telegramBot, nil
}
