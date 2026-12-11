package app

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/yaml.v3"

	_ "modernc.org/sqlite"
)

var (
	Logger   *zap.Logger
	Meta     *sql.DB
	Cfg      *Config
	workerWG sync.WaitGroup
)

// AddWorker 在启动一个长期 worker goroutine 时调用（与 DoneWorker 成对）。
func AddWorker() { workerWG.Add(1) }

// DoneWorker 在 worker goroutine 退出时调用。
func DoneWorker() { workerWG.Done() }

// WaitWorkers 阻塞直到所有已登记 worker 退出；供 main 在 signal 之后调用。
func WaitWorkers() { workerWG.Wait() }

func Init(ctx context.Context) error {
	{
		encoderConfig := zap.NewProductionEncoderConfig()
		encoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
			enc.AppendString(t.Format("2006-01-02 15:04:05.000"))
		}
		encoderConfig.CallerKey = "caller"
		encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
		encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder

		consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)
		consoleCore := zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), zapcore.DebugLevel)
		Logger = zap.New(consoleCore, zap.AddCaller())
	}

	{
		data, err := os.ReadFile("config.yaml")
		if err != nil {
			return fmt.Errorf("read config.yaml: %w", err)
		}
		var cfg Config
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return fmt.Errorf("parse config.yaml: %w", err)
		}
		if cfg.Port == 0 {
			cfg.Port = 3206
		}
		cfg.Meta = strings.TrimSpace(cfg.Meta)
		if cfg.Meta == "" {
			cfg.Meta = "./meta.db"
		}
		if err := cfg.ValidateEngines(); err != nil {
			return fmt.Errorf("config engines: %w", err)
		}
		Cfg = &cfg
		Logger.Info("config loaded", zap.Int("port", Cfg.Port), zap.String("meta", Cfg.Meta), zap.Int("engines", len(Cfg.EngineList())))
	}

	{
		if dir := filepath.Dir(Cfg.Meta); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return fmt.Errorf("create meta dir %q: %w", dir, err)
			}
		}
		if err := acquireMetaLock(Cfg.Meta); err != nil {
			return err
		}
		db, err := sql.Open("sqlite", Cfg.Meta)
		if err != nil {
			releaseMetaLock()
			return err
		}
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
		if err := db.Ping(); err != nil {
			_ = db.Close()
			releaseMetaLock()
			return err
		}
		Meta = db
	}

	if err := initMetaSchema(); err != nil {
		return fmt.Errorf("init meta schema: %w", err)
	}
	if err := initCDCTable(); err != nil {
		return fmt.Errorf("init cdc table: %w", err)
	}
	if err := initSinkTable(); err != nil {
		return fmt.Errorf("init sink table: %w", err)
	}
	if err := initTaskTable(); err != nil {
		return fmt.Errorf("init task table: %w", err)
	}
	if err := InitLuaTaskTables(); err != nil {
		return fmt.Errorf("init lua task tables: %w", err)
	}
	if err := ensureDefaultAdmin(); err != nil {
		return fmt.Errorf("ensure default admin: %w", err)
	}
	return nil
}

func initMetaSchema() error {
	_, err := Meta.Exec(`
CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 1,
  totp_secret TEXT NOT NULL DEFAULT '',
  totp_enabled INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS query_history (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL,
  engine TEXT NOT NULL,
  action TEXT NOT NULL,
  payload TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
  token TEXT PRIMARY KEY,
  user_id INTEGER NOT NULL,
  username TEXT NOT NULL,
  role TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS saved_queries (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  engine TEXT NOT NULL,
  name TEXT NOT NULL,
  sql_text TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL,
  UNIQUE(engine, name)
);
`)
	return err
}

func ensureDefaultAdmin() error {
	var n int
	if err := Meta.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	hash, err := HashPassword("root")
	if err != nil {
		return err
	}
	_, err = Meta.Exec(`
INSERT INTO users (username, password_hash, role, enabled, totp_secret, totp_enabled, created_at)
VALUES (?, ?, ?, 1, '', 0, ?)`,
		"root", hash, RoleAdmin, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return err
	}
	Logger.Info("default admin created", zap.String("username", "root"))
	return nil
}

func Stop() {
	if Meta != nil {
		_ = Meta.Close()
	}
	releaseMetaLock()
	if Logger != nil {
		_ = Logger.Sync()
	}
}
