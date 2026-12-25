package config

import (
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv                 string
	Port                   string
	DBHost                 string
	DBPort                 string
	DBUser                 string
	DBPass                 string
	DBName                 string
	DBSSLMode              string
	DatabaseURL            string
	FrontendURL            string
	AllowedOrigins         []string
	TrustedProxies         []string
	AutoMigrate            bool
	DummyData              bool
	JWTSecret              string
	CertEncryptionKey      string
	BootstrapAdminEmail    string
	BootstrapAdminPassword string
	UploadsDir             string
	R2AccountID            string
	R2AccessKeyID          string
	R2SecretAccessKey      string
	R2Bucket               string
	R2PublicURL            string
	R2PrivateBucket        string
	SMTPHost               string
	SMTPPort               int
	SMTPUser               string
	SMTPPass               string
	SMTPFrom               string
	DisableMail            bool
	LogFormat              string
	LogLevel               string
	MetricsToken           string
}

// Load carrega la configuració des de variables d'entorn (i opcionalment .env en local).
func Load() Config {
	_ = godotenv.Load()

	originsRaw := getEnv("ALLOWED_ORIGINS", "http://localhost:5173")
	var origins []string
	for _, o := range strings.Split(originsRaw, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" && trimmed != "*" {
			origins = append(origins, trimmed)
		}
	}

	smtpPort, err := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	if err != nil {
		smtpPort = 587
	}

	disableMail := strings.EqualFold(getEnv("DISABLE_MAIL", "true"), "true")
	autoMigrate := !strings.EqualFold(getEnv("AUTO_MIGRATE", "true"), "false")
	dummyData := strings.EqualFold(getEnv("DUMMIE_DATA", getEnv("DUMMY_DATA", "false")), "true")

	proxiesRaw := getEnv("TRUSTED_PROXIES", "127.0.0.1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16")
	var trustedProxies []string
	for _, p := range strings.Split(proxiesRaw, ",") {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			trustedProxies = append(trustedProxies, trimmed)
		}
	}

	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "hercules")
	dbPass := firstNonEmptyEnv("DB_PASS", "DB_PASSWORD", "hercules_dev_password")
	dbName := getEnv("DB_NAME", "hercules")
	dbSSLMode := getEnv("DB_SSLMODE", "disable")

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		databaseURL = buildPostgresURL(dbHost, dbPort, dbUser, dbPass, dbName, dbSSLMode)
	}

	return Config{
		AppEnv:                 getEnv("APP_ENV", "development"),
		Port:                   getEnv("PORT", "8080"),
		DBHost:                 dbHost,
		DBPort:                 dbPort,
		DBUser:                 dbUser,
		DBPass:                 dbPass,
		DBName:                 dbName,
		DBSSLMode:              dbSSLMode,
		DatabaseURL:            databaseURL,
		FrontendURL:            strings.TrimRight(getEnv("FRONTEND_URL", "http://localhost:5173"), "/"),
		AllowedOrigins:         origins,
		TrustedProxies:         trustedProxies,
		AutoMigrate:            autoMigrate,
		DummyData:              dummyData,
		JWTSecret:              getEnv("JWT_SECRET", ""),
		CertEncryptionKey:      getEnv("CERT_ENCRYPTION_KEY", ""),
		BootstrapAdminEmail:    strings.TrimSpace(getEnv("BOOTSTRAP_ADMIN_EMAIL", "")),
		BootstrapAdminPassword: getEnv("BOOTSTRAP_ADMIN_PASSWORD", ""),
		UploadsDir:             getEnv("UPLOADS_DIR", "./uploads"),
		R2AccountID:            getEnv("R2_ACCOUNT_ID", ""),
		R2AccessKeyID:          getEnv("R2_ACCESS_KEY_ID", ""),
		R2SecretAccessKey:      getEnv("R2_SECRET_ACCESS_KEY", ""),
		R2Bucket:               getEnv("R2_BUCKET", ""),
		R2PublicURL:            strings.TrimRight(getEnv("R2_PUBLIC_URL", ""), "/"),
		R2PrivateBucket:        getEnv("R2_PRIVATE_BUCKET", ""),
		SMTPHost:               getEnv("SMTP_HOST", ""),
		SMTPPort:               smtpPort,
		SMTPUser:               getEnv("SMTP_USER", ""),
		SMTPPass:               getEnv("SMTP_PASS", ""),
		SMTPFrom:               getEnv("SMTP_FROM", "noreply@example.com"),
		DisableMail:            disableMail,
		LogFormat:              getEnv("LOG_FORMAT", "json"),
		LogLevel:               getEnv("LOG_LEVEL", "info"),
		MetricsToken:           getEnv("METRICS_TOKEN", ""),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func firstNonEmptyEnv(primary, secondary, fallback string) string {
	if v, ok := os.LookupEnv(primary); ok && v != "" {
		return v
	}
	if v, ok := os.LookupEnv(secondary); ok && v != "" {
		return v
	}
	return fallback
}

func buildPostgresURL(host, port, user, pass, name, sslMode string) string {
	q := url.Values{}
	if sslMode != "" {
		q.Set("sslmode", sslMode)
	}
	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, pass),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + strings.TrimLeft(name, "/"),
		RawQuery: q.Encode(),
	}
	return u.String()
}
