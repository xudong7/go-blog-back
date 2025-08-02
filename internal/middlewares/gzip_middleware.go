package middlewares

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"github.com/gin-gonic/gin"
	"net"
	"net/http"
	"strings"
)

// Gzip压缩中间件
func Gzip() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查客户端是否支持gzip
		if !shouldGzip(c.Request.Header.Get("Accept-Encoding")) {
			c.Next()
			return
		}

		// 设置响应头
		c.Header("Content-Encoding", "gzip")
		c.Header("Vary", "Accept-Encoding")

		// 替换writer
		writer := newGzipWriter(c.Writer)
		c.Writer = writer
		defer writer.Close()

		c.Next()
	}
}

// 检查是否应该使用gzip压缩
func shouldGzip(acceptEncoding string) bool {
	if acceptEncoding == "" {
		return false
	}
	
	encodings := strings.Split(acceptEncoding, ",")
	for _, encoding := range encodings {
		if strings.TrimSpace(encoding) == "gzip" {
			return true
		}
	}
	return false
}

// Gzip响应写入器
type gzipWriter struct {
	gin.ResponseWriter
	writer *gzip.Writer
}

// 创建新的gzip写入器
func newGzipWriter(writer gin.ResponseWriter) *gzipWriter {
	gz := gzip.NewWriter(writer)
	return &gzipWriter{
		ResponseWriter: writer,
		writer:         gz,
	}
}

// 写入响应数据
func (w *gzipWriter) Write(data []byte) (int, error) {
	return w.writer.Write(data)
}

// 写入头部
func (w *gzipWriter) WriteHeader(code int) {
	w.ResponseWriter.Header().Del("Content-Length")
	w.ResponseWriter.WriteHeader(code)
}

// 关闭写入器
func (w *gzipWriter) Close() error {
	if w.writer != nil {
		return w.writer.Close()
	}
	return nil
}

// 实现http.Hijacker接口
func (w *gzipWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := w.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, fmt.Errorf("gzip writer cannot hijack")
}

// 实现http.Flusher接口
func (w *gzipWriter) Flush() {
	w.writer.Flush()
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}