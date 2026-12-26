package main

import (
	"crypto/subtle"
	"embed"
	"fmt"
	"html/template"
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

//go:embed templates
var templatesFS embed.FS

// pageTemplates 启动时解析一次，供各处理函数复用。
// 注意：create.html 是静态 Vue 页面（含 {{ }} 语法），不在此解析，由 renderCreatePage 以原始内容输出。
var pageTemplates = template.Must(template.ParseFS(templatesFS, "templates/home.html", "templates/not_found.html", "templates/docs.html"))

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
	DatabaseURL string // PostgreSQL 连接字符串（由 POSTGRES_* 拆分配置生成）
	CodeLength  int    // 短链接码长度，默认 4
	APISecret   string // API Secret，如果设置则创建短链接时需要验证
	EnableUI    bool   // 是否启用前端界面，默认 false，仅提供接口访问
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

	config.DatabaseURL = buildDatabaseURL()

	config.APISecret = os.Getenv("API_SECRET")

	config.EnableUI = envBool("ENABLE", false)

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

func envBool(key string, fallback bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch value {
	case "":
		return fallback
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		log.Printf("无效的 %s 配置 %q，使用默认值 %v", key, value, fallback)
		return fallback
	}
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
	if !config.EnableUI || wantsJSON(c) {
		c.JSON(http.StatusNotFound, gin.H{"error": "短链接不存在"})
		return
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(http.StatusNotFound)
	if err := pageTemplates.ExecuteTemplate(c.Writer, "not_found.html", nil); err != nil {
		log.Printf("渲染 404 页面失败: %v", err)
	}
}

func initDB() {
	var err error
	maxRetries := 3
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

	// 增加访问次数（暂时注释掉，减轻数据库写压力）
	// db.Model(&link).Update("visit_count", gorm.Expr("visit_count + 1"))

	c.Redirect(http.StatusMovedPermanently, link.URL)
}

func root(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := pageTemplates.ExecuteTemplate(c.Writer, "home.html", nil); err != nil {
		log.Printf("渲染首页失败: %v", err)
	}
}

// renderCreatePage 输出单页生成器（静态 Vue 页面）
func renderCreatePage(c *gin.Context) {
	data, err := templatesFS.ReadFile("templates/create.html")
	if err != nil {
		c.String(http.StatusInternalServerError, "页面资源缺失")
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}

func docs(c *gin.Context) {
	baseURL := requestBaseURL(c)
	shortExample := fmt.Sprintf("%s%sabc1", baseURL, config.BasePath)

	data := struct {
		BaseURL      string
		ShortExample string
	}{
		BaseURL:      baseURL,
		ShortExample: shortExample,
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := pageTemplates.ExecuteTemplate(c.Writer, "docs.html", data); err != nil {
		log.Printf("渲染文档页失败: %v", err)
	}
}

func uiDisabled(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{"error": "界面未启用"})
}

func setupRouter() *gin.Engine {
	r := gin.Default()

	if !config.EnableUI {
		// 未启用界面时，前端页面路径统一返回 404
		r.GET("/", uiDisabled)
		r.GET("/docs", uiDisabled)
		r.GET("/create", uiDisabled)
	} else {
		// 根路径
		r.GET("/", root)

		// 使用说明
		r.GET("/docs", docs)

		// 短链接生成器（图形界面）
		r.GET("/create", renderCreatePage)
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 创建短链接
	r.POST("/shorten", createShortLink)

	// 短链接访问路径
	r.GET(config.BasePath+":code", redirect)

	return r
}

func main() {
	// 加载配置
	loadConfig()

	initDB()

	r := setupRouter()

	addr := ":" + config.Port
	fmt.Printf("服务启动在 %s\n", addr)
	fmt.Printf("域名: %s\n", config.Domain)
	fmt.Printf("基础路径: %s\n", config.BasePath)
	if config.EnableUI {
		fmt.Println("前端界面: 已启用")
	} else {
		fmt.Println("前端界面: 未启用（仅提供接口访问）")
	}
	log.Fatal(r.Run(addr))
}
