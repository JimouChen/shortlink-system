package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/cloudwego/kitex/server"
	shortlink "shortlink.backend/kitex_gen/shortlink"
	"shortlink.backend/kitex_gen/shortlink/shortlinkservice"
	"shortlink.backend/service"
)

// 全局服务实例，避免每次请求都创建新实例
var globalServiceImpl *service.ShortlinkServiceImpl

func main() {
	// 解析命令行参数
	port := flag.Int("p", 8888, "Port to listen on")
	bloomFilterEnabled := flag.Bool("bf_search", false, "Enable bloom filter search for short links (default: false)")
	flag.Parse()

	// 初始化全局服务实例
	globalServiceImpl = service.NewShortlinkServiceImpl(*bloomFilterEnabled)

	// 创建Kitex服务器
	svr := shortlinkservice.NewServer(globalServiceImpl, server.WithServiceAddr(&net.TCPAddr{Port: *port}))

	// 启动HTTP服务器用于重定向
	go startRedirectServer()

	// 优雅退出
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		klog.Info("Shutting down server...")
		svr.Stop()
	}()

	// 启动服务器
	fmt.Printf("Starting server at port %d...\n", *port)
	if err := svr.Run(); err != nil {
		klog.Fatal("Server error", err)
	}
}

// 添加CORS支持的中间件
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type")
		
		// 处理预检请求
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

// 启动HTTP服务器用于API和重定向
// 处理查询短链接API请求
func handleGetRedirectURL(w http.ResponseWriter, r *http.Request) {
	// 从URL路径中提取短链接码
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":false,"message":"短链接码无效"}`))
		return
	}
	
	shortCode := pathParts[3]
	if shortCode == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":false,"message":"短链接码不能为空"}`))
		return
	}

	// 使用全局服务实例获取长链接
	response, err := globalServiceImpl.GetLongURL(context.Background(), &shortlink.GetLongURLRequest{ShortCode: shortCode})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":false,"message":"服务错误"}`))
		return
	}

	// 返回JSON响应
	w.Header().Set("Content-Type", "application/json")
	result := map[string]interface{}{
		"success": response.Success,
		"message": response.Message,
		"url":     response.URL,
	}
	json.NewEncoder(w).Encode(result)
}

func startRedirectServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/r/", handleRedirect)
	mux.HandleFunc("/api/generate", handleGenerateShortlink)
	mux.HandleFunc("/api/redirect/", handleGetRedirectURL) // 添加查询短链接API

	// 启动HTTP服务器在8080端口
	go func() {
		log.Println("Starting HTTP server for API and redirect on :8080...")
		server := &http.Server{
			Addr:    ":8080",
			Handler: enableCORS(mux),
		}
		if err := server.ListenAndServe(); err != nil {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()
}

// 处理生成短链接的HTTP请求
func handleGenerateShortlink(w http.ResponseWriter, r *http.Request) {
	// 解析URL参数
	url := r.URL.Query().Get("url")
	if url == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":false,"message":"URL不能为空"}`))
		return
	}

	// 使用全局服务实例生成短链接
	response, err := globalServiceImpl.GenerateShortURL(context.Background(), &shortlink.GenerateShortURLRequest{URL: url})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":false,"message":"服务错误"}`))
		return
	}

	// 返回JSON响应
	w.Header().Set("Content-Type", "application/json")
	// 将gRPC响应转换为前端期望的格式
	result := map[string]interface{}{
		"success":  response.Success,
		"message":  response.Message,
		"shortURL": response.ShortURL,
	}
	json.NewEncoder(w).Encode(result)
}

// 处理短链接重定向请求
func handleRedirect(w http.ResponseWriter, r *http.Request) {
	shortCode := r.URL.Path[len("/r/"):]
	if shortCode == "" {
		http.NotFound(w, r)
		return
	}

	// 使用全局服务实例获取长链接
	response, err := globalServiceImpl.GetLongURL(context.Background(), &shortlink.GetLongURLRequest{ShortCode: shortCode})
	if err != nil || !response.Success || response.URL == "" {
		http.NotFound(w, r)
		return
	}

	// 重定向到长链接
	http.Redirect(w, r, response.URL, http.StatusMovedPermanently)
}