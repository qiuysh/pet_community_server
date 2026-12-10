package config

import (
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config 应用配置（统一从 config.yaml 加载）
type Config struct {
	Server     ServerConfig     `yaml:"server"`
	Database   DatabaseConfig   `yaml:"database"`
	JWT        JWTConfig        `yaml:"jwt"`
	Scheduler  SchedulerConfig  `yaml:"scheduler"`
	Redis      RedisConfig      `yaml:"redis"`
	RateLimit  RateLimitConfig  `yaml:"rate_limit"`
	Storage    StorageConfig    `yaml:"storage"`
	Admin      AdminConfig      `yaml:"admin"`
	ThirdParty ThirdPartyConfig `yaml:"third_party"`
	QRCode     QRCodeConfig     `yaml:"qrcode"`
	Maps       MapsConfig       `yaml:"maps"`
}

const (
	// DefaultMapTileURL 默认动态定位地图瓦片地址（OSM 公开瓦片，免 Key）
	DefaultMapTileURL = "https://tile.openstreetmap.org/{z}/{x}/{y}.png"
	// DefaultMapAttribution 默认瓦片署名，随瓦片一起公开给前台
	DefaultMapAttribution = "© OpenStreetMap contributors"
)

// MapsConfig 动态定位地图瓦片配置；会经公开站点接口下发给前台，禁止填私密 Key
type MapsConfig struct {
	TileURL     string `yaml:"tile_url"`
	Attribution string `yaml:"attribution"`
}

// QRCodeConfig 活动签到二维码 HMAC 签名配置
type QRCodeConfig struct {
	// Secret 签到码签名密钥；留空则启动时随机生成并告警（重启会使旧码失效）
	Secret string `yaml:"secret"`
}

// ThirdPartyConfig 第三方登录（微信 / 微博 / QQ）配置。
// 安全约定：openID 只能由服务端调用平台 OAuth 接口换取，禁止用前端传入的 code 拼装，
// 否则任何客户端都能伪造任意第三方身份登录。
type ThirdPartyConfig struct {
	// DemoMode 演示模式：不调用真实 OAuth，直接用 code 派生稳定 openID。
	// 仅供本地联调；非 development 环境下会被强制忽略（视为未配置）。
	DemoMode bool                     `yaml:"demo_mode"`
	WeChat   ThirdPartyPlatformConfig `yaml:"wechat"`
	Weibo    ThirdPartyPlatformConfig `yaml:"weibo"`
	QQ       ThirdPartyPlatformConfig `yaml:"qq"`
}

// ThirdPartyPlatformConfig 单个第三方平台的 OAuth 配置。
type ThirdPartyPlatformConfig struct {
	// AppID / AppSecret 平台分配的客户端凭据，任一为空视为未配置
	AppID     string `yaml:"app_id"`
	AppSecret string `yaml:"app_secret"`
	// RedirectURI 授权回调地址，微信/微博换取 token 时通常需要与申请时一致
	RedirectURI string `yaml:"redirect_uri"`
	// TokenURL / UserInfoURL 可选覆盖，便于自建代理或测试打桩；留空用官方地址
	TokenURL    string `yaml:"token_url"`
	UserInfoURL string `yaml:"user_info_url"`
}

// Configured 是否具备发起 OAuth 换取的最小凭据
func (c ThirdPartyPlatformConfig) Configured() bool {
	return c.AppID != "" && c.AppSecret != ""
}

// AdminConfig 初始超级管理员配置（仅在库中没有后台账号时用于首次创建）
type AdminConfig struct {
	// InitialUsername 初始超管用户名
	InitialUsername string `yaml:"initial_username"`
	// InitialPassword 初始超管口令；留空则随机生成并打印一次到日志
	InitialPassword string `yaml:"initial_password"`
}

// 存储驱动：local 本地磁盘；oss / s3 为 S3 兼容对象存储（阿里云 OSS、腾讯云 COS、MinIO 等）
const (
	StorageDriverLocal = "local"
	StorageDriverOSS   = "oss"
	StorageDriverS3    = "s3"
)

// DefaultUploadBaseURL 本地驱动的默认对外访问前缀（需与静态路由挂载路径一致）
const DefaultUploadBaseURL = "/api/v1/uploads"

// DefaultUploadRoot 本地驱动的默认落盘根目录
const DefaultUploadRoot = "public/uploads"

// StorageConfig 文件存储配置。业务层统一通过 utils.Storage 读写，
// 切换本地磁盘 / 对象存储只改配置，不改业务代码。
type StorageConfig struct {
	// Driver 存储驱动：local | oss | s3
	Driver string             `yaml:"driver"`
	Local  LocalStorageConfig `yaml:"local"`
	OSS    OSSStorageConfig   `yaml:"oss"`
}

// LocalStorageConfig 本地磁盘驱动配置
type LocalStorageConfig struct {
	// Root 落盘根目录（相对进程工作目录，亦可填绝对路径）
	Root string `yaml:"root"`
	// BaseURL 对外访问前缀，必须与静态路由挂载路径一致
	BaseURL string `yaml:"base_url"`
}

// OSSStorageConfig S3 兼容对象存储配置
type OSSStorageConfig struct {
	// Endpoint 对象存储端点，形如 oss-cn-hangzhou.aliyuncs.com 或 127.0.0.1:9000
	Endpoint string `yaml:"endpoint"`
	// Region 签名用区域，MinIO 默认 us-east-1
	Region string `yaml:"region"`
	// Bucket 桶名
	Bucket string `yaml:"bucket"`
	// AccessKeyID / AccessKeySecret 访问密钥
	AccessKeyID     string `yaml:"access_key_id"`
	AccessKeySecret string `yaml:"access_key_secret"`
	// KeyPrefix object key 统一前缀（如 uploads），留空则直放桶根
	KeyPrefix string `yaml:"key_prefix"`
	// BaseURL 对外访问域名（CDN / 自定义域名），留空按 endpoint + bucket 自动拼接
	BaseURL string `yaml:"base_url"`
	// UseSSL 是否使用 https
	UseSSL bool `yaml:"use_ssl"`
	// PathStyle true=路径风格 https://endpoint/bucket/key（MinIO）；
	// false=虚拟主机风格 https://bucket.endpoint/key（阿里云 OSS / 腾讯云 COS / S3）
	PathStyle bool `yaml:"path_style"`
}

// DefaultStorageConfig 存储配置默认值（本地磁盘 + /api/v1/uploads 前缀）
func DefaultStorageConfig() StorageConfig {
	return StorageConfig{
		Driver: StorageDriverLocal,
		Local: LocalStorageConfig{
			Root:    DefaultUploadRoot,
			BaseURL: DefaultUploadBaseURL,
		},
		OSS: OSSStorageConfig{
			KeyPrefix: "uploads",
			Region:    "us-east-1",
			UseSSL:    true,
		},
	}
}

// ServerConfig 服务监听相关配置
type ServerConfig struct {
	Host    string `yaml:"host"`
	Port    int    `yaml:"port"`
	Timeout int    `yaml:"timeout"`
	// Env 运行环境：development / test / production（缺省按 production 处理）
	Env string `yaml:"env"`
}

// IsDev 是否开发环境。开发环境才允许把验证码回传到接口响应，便于联调。
func IsDev() bool {
	if Cfg == nil {
		return false
	}
	return isDevEnv(Cfg.Server.Env)
}

// isDevEnv 判断给定环境名是否为开发环境（Cfg 未就绪时也可用）
func isDevEnv(env string) bool {
	switch strings.ToLower(strings.TrimSpace(env)) {
	case "dev", "development", "local":
		return true
	default:
		return false
	}
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"database"`
}

// JWTConfig JWT 配置。
// TTL 字段单位均为小时；未配置或 <=0 时回退到内置默认值（见 AdminTokenTTL 等方法）。
type JWTConfig struct {
	Secret string `yaml:"secret"`
	// AdminTokenTTLHours 后台管理员令牌有效期，默认 24h
	AdminTokenTTLHours int `yaml:"admin_token_ttl_hours"`
	// UserAccessTTLHours 前台用户 Access Token 有效期，默认 24h
	UserAccessTTLHours int `yaml:"user_access_ttl_hours"`
	// UserRefreshTTLHours 前台用户 Refresh Token 有效期（未勾选记住），默认 2h
	UserRefreshTTLHours int `yaml:"user_refresh_ttl_hours"`
	// UserRefreshRememberTTLHours 勾选记住时的 Refresh Token 有效期，默认 168h（7d）
	UserRefreshRememberTTLHours int `yaml:"user_refresh_remember_ttl_hours"`
}

const (
	defaultAdminTokenTTLHours          = 24
	defaultUserAccessTTLHours          = 24
	defaultUserRefreshTTLHours         = 2
	defaultUserRefreshRememberTTLHours = 168
)

// AdminTokenTTL 返回后台管理员令牌有效期
func (c JWTConfig) AdminTokenTTL() time.Duration {
	return tokenTTL(c.AdminTokenTTLHours, defaultAdminTokenTTLHours)
}

// UserAccessTTL 返回前台用户 Access Token 有效期
func (c JWTConfig) UserAccessTTL() time.Duration {
	return tokenTTL(c.UserAccessTTLHours, defaultUserAccessTTLHours)
}

// UserRefreshTTL 返回前台用户 Refresh Token 有效期；remember 决定使用长期档位
func (c JWTConfig) UserRefreshTTL(remember bool) time.Duration {
	if remember {
		return tokenTTL(c.UserRefreshRememberTTLHours, defaultUserRefreshRememberTTLHours)
	}
	return tokenTTL(c.UserRefreshTTLHours, defaultUserRefreshTTLHours)
}

// tokenTTL 将小时数转为 Duration，<=0 时回退默认值（兼容直接构造 Config 的测试与旧配置）
func tokenTTL(hours, fallback int) time.Duration {
	if hours <= 0 {
		hours = fallback
	}
	return time.Duration(hours) * time.Hour
}

// SchedulerConfig 定制/定时任务 cron（含秒字段，配合 cron.WithSeconds）
type SchedulerConfig struct {
	StatsCron            string `yaml:"stats_cron"`
	NotificationCron     string `yaml:"notification_cron"`
	ScheduledPostCron    string `yaml:"scheduled_post_cron"`
	StatsStartupDelaySec int    `yaml:"stats_startup_delay_sec"`
}

// defaultConfig 代码内默认值（YAML 未写的字段保留默认）
func defaultConfig() Config {
	return Config{
		Server: ServerConfig{
			Host:    "0.0.0.0",
			Port:    8083,
			Timeout: 30,
		},
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     3306,
			User:     "root",
			Password: "",
			DBName:   "pet_community",
		},
		JWT: JWTConfig{
			Secret:                      "pet-community-secret-key",
			AdminTokenTTLHours:          defaultAdminTokenTTLHours,
			UserAccessTTLHours:          defaultUserAccessTTLHours,
			UserRefreshTTLHours:         defaultUserRefreshTTLHours,
			UserRefreshRememberTTLHours: defaultUserRefreshRememberTTLHours,
		},
		Scheduler: SchedulerConfig{
			StatsCron:            "0 0 2 * * *",
			NotificationCron:     "0 * * * * *",
			ScheduledPostCron:    "0 */5 * * * *",
			StatsStartupDelaySec: 5,
		},
		Redis: RedisConfig{
			Enabled:  false,
			Host:     "localhost",
			Port:     6379,
			Password: "",
			DB:       0,
			PoolSize: 10,
		},
		RateLimit: RateLimitConfig{
			Enabled:         true,
			PerIPPerRoute:   100,
			PerIPGlobal:     500,
			PerUserPerRoute: 100,
			WindowSeconds:   60,
		},
		Storage: DefaultStorageConfig(),
		Maps: MapsConfig{
			TileURL:     DefaultMapTileURL,
			Attribution: DefaultMapAttribution,
		},
	}
}

// Load 从 config.yaml 加载配置（不分环境，不读取 .env）
func Load() {
	path, err := resolveConfigPath()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if err := loadFromFile(path); err != nil {
		log.Fatalf("config: %v", err)
	}
	log.Printf("config loaded from %s", path)
}

// LoadFile 从指定 YAML 路径加载，主要用于测试
func LoadFile(path string) {
	if err := loadFromFile(path); err != nil {
		log.Fatalf("config: %v", err)
	}
}

func loadFromFile(path string) error {
	cfg := defaultConfig()

	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", path, err)
	}
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return fmt.Errorf("failed to parse %s: %w", path, err)
	}
	if err := validateConfig(&cfg); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	Cfg = &cfg
	return nil
}

// Addr 返回监听地址 host:port
func (c *Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

func resolveConfigPath() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("getwd: %w", err)
	}

	// 与原 .env 同级：server/config.yaml（cwd 为 server 或仓库根均可）
	candidates := []string{
		filepath.Join(cwd, "config.yaml"),
		filepath.Join(cwd, "server", "config.yaml"),
		filepath.Join(cwd, "..", "config.yaml"),
		filepath.Join(cwd, "..", "server", "config.yaml"),
	}

	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("config.yaml not found, searched: %v", candidates)
}

func validateConfig(cfg *Config) error {
	if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
		return fmt.Errorf("server.port out of range: %d", cfg.Server.Port)
	}
	if cfg.Database.Host == "" {
		return fmt.Errorf("database.host is required")
	}
	if cfg.Database.Port < 1 || cfg.Database.Port > 65535 {
		return fmt.Errorf("database.port out of range: %d", cfg.Database.Port)
	}
	if cfg.Database.User == "" {
		return fmt.Errorf("database.username is required")
	}
	if cfg.Database.DBName == "" {
		return fmt.Errorf("database.database is required")
	}
	if cfg.JWT.Secret == "" {
		return fmt.Errorf("jwt.secret is required")
	}
	if len(cfg.JWT.Secret) < 16 {
		return fmt.Errorf("jwt.secret length must be >= 16")
	}
	if cfg.JWT.AdminTokenTTLHours < 0 || cfg.JWT.UserAccessTTLHours < 0 ||
		cfg.JWT.UserRefreshTTLHours < 0 || cfg.JWT.UserRefreshRememberTTLHours < 0 {
		return fmt.Errorf("jwt ttl hours must be >= 0")
	}
	if cfg.Scheduler.StatsCron == "" || cfg.Scheduler.NotificationCron == "" || cfg.Scheduler.ScheduledPostCron == "" {
		return fmt.Errorf("scheduler cron expressions must not be empty")
	}
	if cfg.Redis.Enabled {
		if cfg.Redis.Host == "" {
			return fmt.Errorf("redis.host is required when redis.enabled")
		}
		if cfg.Redis.Port < 1 || cfg.Redis.Port > 65535 {
			return fmt.Errorf("redis.port out of range: %d", cfg.Redis.Port)
		}
	}
	if cfg.RateLimit.WindowSeconds <= 0 {
		cfg.RateLimit.WindowSeconds = 60
	}
	if cfg.RateLimit.PerIPPerRoute <= 0 {
		cfg.RateLimit.PerIPPerRoute = 100
	}
	if cfg.RateLimit.PerIPGlobal <= 0 {
		cfg.RateLimit.PerIPGlobal = 500
	}
	if cfg.RateLimit.PerUserPerRoute <= 0 {
		cfg.RateLimit.PerUserPerRoute = 100
	}
	if err := NormalizeStorageConfig(&cfg.Storage); err != nil {
		return err
	}
	NormalizeMapsConfig(&cfg.Maps)
	// 演示模式的 openID 由 code 派生，等同可伪造身份，只允许开发环境使用
	if cfg.ThirdParty.DemoMode && !isDevEnv(cfg.Server.Env) {
		log.Printf("WARN third_party.demo_mode ignored: only allowed when server.env is development")
		cfg.ThirdParty.DemoMode = false
	}
	return nil
}

// NormalizeMapsConfig 校验地图瓦片配置，非法值回退默认并告警（导出便于测试）
func NormalizeMapsConfig(cfg *MapsConfig) {
	if strings.TrimSpace(cfg.TileURL) == "" {
		cfg.TileURL = DefaultMapTileURL
	}
	if strings.TrimSpace(cfg.Attribution) == "" {
		cfg.Attribution = DefaultMapAttribution
	}
	if !validMapTileURL(cfg.TileURL) {
		log.Printf("WARN maps.tile_url invalid, fallback to default: %q", cfg.TileURL)
		cfg.TileURL = DefaultMapTileURL
	}
	if len(cfg.Attribution) > 200 {
		log.Printf("WARN maps.attribution too long, fallback to default")
		cfg.Attribution = DefaultMapAttribution
	}
}

func validMapTileURL(raw string) bool {
	if !strings.Contains(raw, "{z}") || !strings.Contains(raw, "{x}") || !strings.Contains(raw, "{y}") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	switch u.Scheme {
	case "https":
	case "http":
		if u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" {
			return false
		}
	default:
		return false
	}
	for key := range u.Query() {
		k := strings.ToLower(key)
		if strings.Contains(k, "key") || strings.Contains(k, "token") || strings.Contains(k, "secret") || strings.Contains(k, "access_key") {
			return false
		}
	}
	return true
}

// NormalizeStorageConfig 规范化并校验存储配置（导出便于测试与复用）
func NormalizeStorageConfig(cfg *StorageConfig) error {
	cfg.Driver = strings.ToLower(strings.TrimSpace(cfg.Driver))
	if cfg.Driver == "" {
		cfg.Driver = StorageDriverLocal
	}
	switch cfg.Driver {
	case StorageDriverLocal, StorageDriverOSS, StorageDriverS3:
	default:
		return fmt.Errorf("storage.driver must be one of local/oss/s3, got %q", cfg.Driver)
	}

	cfg.Local.Root = strings.TrimSpace(cfg.Local.Root)
	if cfg.Local.Root == "" {
		cfg.Local.Root = DefaultUploadRoot
	}
	cfg.Local.BaseURL = normalizeURLPrefix(cfg.Local.BaseURL, DefaultUploadBaseURL)
	if err := validateLocalBaseURL(cfg.Local.BaseURL); err != nil {
		return err
	}

	if cfg.Driver == StorageDriverLocal {
		return nil
	}

	oss := &cfg.OSS
	oss.Endpoint = strings.TrimSpace(oss.Endpoint)
	oss.Region = strings.TrimSpace(oss.Region)
	oss.Bucket = strings.TrimSpace(oss.Bucket)
	oss.AccessKeyID = strings.TrimSpace(oss.AccessKeyID)
	oss.AccessKeySecret = strings.TrimSpace(oss.AccessKeySecret)
	oss.KeyPrefix = strings.Trim(oss.KeyPrefix, "/")
	oss.BaseURL = strings.TrimSuffix(strings.TrimSpace(oss.BaseURL), "/")

	switch {
	case oss.Endpoint == "":
		return errors.New("storage.oss.endpoint is required when storage.driver is oss/s3")
	case oss.Bucket == "":
		return errors.New("storage.oss.bucket is required when storage.driver is oss/s3")
	case oss.AccessKeyID == "" || oss.AccessKeySecret == "":
		return errors.New("storage.oss.access_key_id / access_key_secret are required when storage.driver is oss/s3")
	}
	if oss.Region == "" {
		oss.Region = "us-east-1"
	}
	return nil
}

// normalizeURLPrefix 规范化 URL 前缀：去尾部斜杠，缺前导斜杠时补齐（绝对地址除外）
func normalizeURLPrefix(raw, fallback string) string {
	p := strings.TrimSpace(raw)
	if p == "" {
		return fallback
	}
	p = strings.TrimRight(p, "/")
	if p == "" {
		return fallback
	}
	if !strings.HasPrefix(p, "/") && !strings.Contains(p, "://") {
		p = "/" + p
	}
	return p
}

// validateLocalBaseURL 约束本地对外前缀，避免误配成 /api 导致 CSRF 写接口被整段豁免。
// 规则：相对路径；末段必须为 uploads（如 /api/v1/uploads、/uploads）。
func validateLocalBaseURL(baseURL string) error {
	if strings.Contains(baseURL, "://") {
		return errors.New("storage.local.base_url must be a relative path (e.g. /api/v1/uploads)")
	}
	if !strings.HasPrefix(baseURL, "/") {
		return fmt.Errorf("storage.local.base_url must start with /, got %q", baseURL)
	}
	if strings.Contains(baseURL, "..") {
		return errors.New("storage.local.base_url must not contain ..")
	}
	trimmed := strings.Trim(baseURL, "/")
	if trimmed == "" {
		return errors.New("storage.local.base_url is empty")
	}
	parts := strings.Split(trimmed, "/")
	if parts[len(parts)-1] != "uploads" {
		return fmt.Errorf("storage.local.base_url must end with /uploads (got %q); broader prefixes would bypass CSRF on API writes", baseURL)
	}
	return nil
}
