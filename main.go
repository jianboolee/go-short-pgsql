package main

import (
	"crypto/subtle"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	nanoid "github.com/matoous/go-nanoid/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type ShortLink struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Code       string    `gorm:"uniqueIndex;not null" json:"code"`
	URL        string    `gorm:"uniqueIndex;not null" json:"url" binding:"required"`
	VisitCount uint      `gorm:"default:0" json:"visit_count"`
	CreatedAt  time.Time `json:"created_at"`
}

type Config struct {
	Domain      string // 自定义域名，如 short.example.com
	BasePath    string // 基础路径，如 /s/ 或空字符串
	Port        string // 服务端口
	DatabaseURL string // PostgreSQL 连接字符串
	CodeLength  int    // 短链接码长度，默认 4
	APISecret   string // API Secret，如果设置则创建短链接时需要验证
}

var db *gorm.DB
var config Config

func loadConfig() {
	config.Domain = os.Getenv("DOMAIN")

	config.BasePath = os.Getenv("BASE_PATH")
	if config.BasePath != "" {
		// 确保路径以 / 开头
		if !strings.HasPrefix(config.BasePath, "/") {
			config.BasePath = "/" + config.BasePath
		}
		// 确保路径以 / 结尾
		if !strings.HasSuffix(config.BasePath, "/") {
			config.BasePath += "/"
		}
	} else {
		config.BasePath = "/"
	}

	config.Port = os.Getenv("PORT")
	if config.Port == "" {
		config.Port = "8080"
	}

	config.DatabaseURL = os.Getenv("DATABASE_URL")
	if config.DatabaseURL == "" {
		config.DatabaseURL = buildDatabaseURL()
	}

	config.APISecret = os.Getenv("API_SECRET")

	// 读取短链接码长度，默认 4
	codeLengthStr := os.Getenv("CODE_LENGTH")
	if codeLengthStr == "" {
		config.CodeLength = 4
	} else {
		length, err := strconv.Atoi(codeLengthStr)
		if err != nil || length <= 0 {
			config.CodeLength = 4
		} else {
			config.CodeLength = length
		}
	}
}

func buildDatabaseURL() string {
	host := envOrDefault("POSTGRES_HOST", "localhost")
	port := envOrDefault("POSTGRES_PORT", "5432")
	user := envOrDefault("POSTGRES_USER", "postgres")
	password := envOrDefault("POSTGRES_PASSWORD", "postgres")
	database := envOrDefault("POSTGRES_DB", "go_short")
	sslMode := envOrDefault("POSTGRES_SSLMODE", "disable")

	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   fmt.Sprintf("%s:%s", host, port),
		Path:   "/" + database,
	}

	query := dsn.Query()
	query.Set("sslmode", sslMode)
	dsn.RawQuery = query.Encode()

	return dsn.String()
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func requireAPISecret(c *gin.Context) bool {
	if config.APISecret == "" {
		return true
	}

	apiSecret := c.GetHeader("X-API-Secret")
	if apiSecret == "" {
		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			apiSecret = strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		}
	}

	if subtle.ConstantTimeCompare([]byte(apiSecret), []byte(config.APISecret)) != 1 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的 API Secret"})
		return false
	}

	return true
}

func wantsJSON(c *gin.Context) bool {
	accept := c.GetHeader("Accept")
	contentType := c.GetHeader("Content-Type")

	if strings.Contains(contentType, "application/json") {
		return true
	}

	if strings.Contains(accept, "application/json") {
		return true
	}

	return false
}

func renderShortLinkNotFound(c *gin.Context) {
	if wantsJSON(c) {
		c.JSON(http.StatusNotFound, gin.H{"error": "短链接不存在"})
		return
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusNotFound, `<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>短链接不存在</title>
  <style>
    body { margin: 0; min-height: 100vh; display: grid; place-items: center; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; color: #172033; background: #f7fafc; }
    main { width: min(560px, calc(100vw - 40px)); }
    .status { margin: 0 0 12px; color: #64748b; font-size: 14px; font-weight: 600; letter-spacing: .08em; text-transform: uppercase; }
    h1 { margin: 0; font-size: 34px; line-height: 1.18; letter-spacing: 0; }
    p { margin: 14px 0 0; color: #475569; font-size: 16px; line-height: 1.7; }
    a { display: inline-flex; margin-top: 24px; color: #0f766e; font-weight: 600; text-decoration: none; }
    a:hover { text-decoration: underline; }
  </style>
</head>
<body>
<main>
  <p class="status">404 Not Found</p>
  <h1>链接不存在</h1>
  <p>这个链接可能已经被删除，或者链接地址输入有误。</p>
</main>
</body>
</html>`)
}

func initDB() {
	var err error
	maxRetries := 10
	for i := 1; i <= maxRetries; i++ {
		db, err = gorm.Open(postgres.Open(config.DatabaseURL), &gorm.Config{})
		if err == nil {
			break
		}

		if i == maxRetries {
			log.Fatalf("初始化数据库失败: %v", err)
		}

		log.Printf("数据库连接失败，准备重试 (%d/%d): %v", i, maxRetries, err)
		time.Sleep(2 * time.Second)
	}

	// 自动迁移
	err = db.AutoMigrate(&ShortLink{})
	if err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
}

// 生成短链接码（使用 nanoid）
func generateCode() (string, error) {
	// 默认字符集：0-9a-zA-Z（62个字符）
	const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	return nanoid.Generate(alphabet, config.CodeLength)
}

// 规范化 URL，支持“任意协议”
func normalizeURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}

	if strings.Contains(raw, "://") || strings.HasPrefix(raw, "//") {
		return raw
	}

	return "//" + raw
}

func requestBaseURL(c *gin.Context) string {
	if config.Domain != "" {
		domain := strings.TrimRight(config.Domain, "/")
		if strings.Contains(domain, "://") {
			return domain
		}

		return fmt.Sprintf("%s://%s", requestProtocol(c), domain)
	}

	return fmt.Sprintf("%s://%s", requestProtocol(c), c.Request.Host)
}

func requestProtocol(c *gin.Context) string {
	if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
		return "https"
	}

	return "http"
}

// 创建短链接
func createShortLink(c *gin.Context) {
	if !requireAPISecret(c) {
		return
	}

	var req struct {
		URL string `json:"url" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 规范化 URL
	normalizedURL := normalizeURL(req.URL)

	// 检查 URL 是否已经存在
	var link ShortLink
	var code string
	result := db.Where("url = ?", normalizedURL).First(&link)
	if result.Error == nil {
		// URL 已存在，返回已有的 code
		code = link.Code
	} else if result.Error == gorm.ErrRecordNotFound {
		// URL 不存在，创建新记录
		// 生成唯一的短链接码
		var err error
		maxRetries := 10
		for i := 0; i < maxRetries; i++ {
			code, err = generateCode()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "生成短链接码失败"})
				return
			}

			// 检查 code 是否已存在
			var codeCheck ShortLink
			codeResult := db.Where("code = ?", code).First(&codeCheck)
			if codeResult.Error == gorm.ErrRecordNotFound {
				// code 不存在，可以使用
				break
			}
			if i == maxRetries-1 {
				// 重试次数用完，返回错误
				c.JSON(http.StatusInternalServerError, gin.H{"error": "生成唯一短链接码失败，请重试"})
				return
			}
		}

		// 创建新记录
		link = ShortLink{
			Code: code,
			URL:  normalizedURL,
		}
		if err := db.Create(&link).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
			return
		}
	} else {
		// 数据库查询错误
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	// 确保 BASE_PATH 正确处理（如果为空，使用 /）
	basePath := config.BasePath

	shortURL := fmt.Sprintf("%s%s%s", requestBaseURL(c), basePath, code)
	c.JSON(http.StatusOK, gin.H{
		"code":        code,
		"short_url":   shortURL,
		"url":         link.URL,
		"visit_count": link.VisitCount,
	})
}

// 重定向到原始URL
func redirect(c *gin.Context) {
	code := c.Param("code")
	var link ShortLink
	if err := db.Where("code = ?", code).First(&link).Error; err != nil {
		renderShortLinkNotFound(c)
		return
	}

	// 增加访问次数
	db.Model(&link).Update("visit_count", gorm.Expr("visit_count + 1"))

	c.Redirect(http.StatusMovedPermanently, link.URL)
}

func root(c *gin.Context) {
	c.Header("Content-Type", "text/plain; charset=utf-8")
	c.String(http.StatusOK, "URL shortener service\nDocs: /docs\nHealth: /health\n")
}

func docs(c *gin.Context) {
	baseURL := requestBaseURL(c)
	shortExample := fmt.Sprintf("%s%sabc1", baseURL, config.BasePath)

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, fmt.Sprintf(`<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Go Short API Docs</title>
  <style>
    body { margin: 0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; color: #1f2937; background: #f8fafc; line-height: 1.6; }
    main { max-width: 860px; margin: 0 auto; padding: 48px 20px 72px; }
    h1 { margin: 0 0 8px; font-size: 34px; line-height: 1.2; }
    h2 { margin-top: 36px; padding-top: 20px; border-top: 1px solid #e5e7eb; font-size: 22px; }
    p { margin: 8px 0 16px; }
    code, pre { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; }
    code { background: #eef2f7; color: #0f172a; padding: 2px 5px; border-radius: 5px; }
    pre { overflow-x: auto; background: #111827; color: #e5e7eb; padding: 16px; border-radius: 8px; }
    pre code { display: block; background: transparent; color: inherit; padding: 0; border-radius: 0; }
    table { width: 100%%; border-collapse: collapse; margin: 12px 0 22px; background: #fff; }
    th, td { text-align: left; padding: 10px 12px; border-bottom: 1px solid #e5e7eb; vertical-align: top; }
    th { background: #f1f5f9; font-weight: 600; }
    .muted { color: #64748b; }
  </style>
</head>
<body>
<main>
  <h1>Go Short API Docs</h1>
  <p class="muted">用于创建和访问短链接的轻量级接口说明。</p>

  <h2>创建短链接</h2>
  <p><code>POST /shorten</code></p>
  <p>如果服务配置了 <code>API_SECRET</code>，请求需要包含 <code>X-API-Secret</code> 请求头。</p>
  <pre><code>curl -X POST %s/shorten \
  -H "Content-Type: application/json" \
  -H "X-API-Secret: your-secret" \
  -d '{"url": "https://www.example.com"}'</code></pre>

  <table>
    <thead><tr><th>字段</th><th>类型</th><th>必填</th><th>说明</th></tr></thead>
    <tbody>
      <tr><td><code>url</code></td><td>string</td><td>是</td><td>需要缩短的原始 URL。</td></tr>
    </tbody>
  </table>

  <p>响应示例：</p>
  <pre><code>{
  "code": "abc1",
  "short_url": "%s",
  "url": "https://www.example.com",
  "visit_count": 0
}</code></pre>

  <h2>访问短链接</h2>
  <p><code>GET /:code</code></p>
  <pre><code>curl -L %s</code></pre>

  <h2>健康检查</h2>
  <p><code>GET /health</code></p>
  <pre><code>curl %s/health</code></pre>

  <h2>错误响应</h2>
  <table>
    <thead><tr><th>状态码</th><th>说明</th></tr></thead>
    <tbody>
      <tr><td>400</td><td>请求体格式错误或缺少 <code>url</code>。</td></tr>
      <tr><td>401</td><td><code>API_SECRET</code> 已配置，但请求没有提供正确的 API Secret。</td></tr>
      <tr><td>404</td><td>短链接不存在。</td></tr>
      <tr><td>500</td><td>生成短链接或数据库操作失败。</td></tr>
    </tbody>
  </table>
</main>
</body>
</html>`, baseURL, shortExample, shortExample, baseURL))
}

func main() {
	// 加载配置
	loadConfig()

	initDB()

	r := gin.Default()

	// 根路径
	r.GET("/", root)

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 使用说明
	r.GET("/docs", docs)

	// 创建短链接
	r.POST("/shorten", createShortLink)

	// 短链接访问路径
	r.GET(config.BasePath+":code", redirect)

	addr := ":" + config.Port
	fmt.Printf("服务启动在 %s\n", addr)
	fmt.Printf("域名: %s\n", config.Domain)
	fmt.Printf("基础路径: %s\n", config.BasePath)
	log.Fatal(r.Run(addr))
}
