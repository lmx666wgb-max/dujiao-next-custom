package config

import (
	"path/filepath"
	"testing"
)

func TestResolveRelativeStoragePaths(t *testing.T) {
	base := filepath.Join(string(filepath.Separator), "www", "wwwroot", "dujiao-next")
	cfg := &Config{}
	cfg.Upload.Dir = "uploads"
	cfg.Log.Dir = ""
	cfg.Database.Driver = "sqlite"
	cfg.Database.DSN = "./db/dujiao.db"

	cfg.resolveRelativeStoragePaths(base)

	if cfg.Upload.Dir != filepath.Join(base, "uploads") {
		t.Fatalf("upload dir = %q", cfg.Upload.Dir)
	}
	if cfg.Log.Dir != filepath.Join(base, "logs") {
		t.Fatalf("log dir = %q", cfg.Log.Dir)
	}
	if cfg.Database.DSN != filepath.Join(base, "db", "dujiao.db") {
		t.Fatalf("sqlite dsn = %q", cfg.Database.DSN)
	}
}

func TestResolveRelativeStoragePathsKeepsAbsoluteAndFileDSN(t *testing.T) {
	base := "/www/wwwroot/dujiao-next"
	cfg := &Config{}
	cfg.Upload.Dir = "/data/uploads"
	cfg.Log.Dir = "/data/logs"
	cfg.Database.Driver = "sqlite"
	cfg.Database.DSN = "file:./db/app.db?cache=shared"

	cfg.resolveRelativeStoragePaths(base)

	if cfg.Upload.Dir != "/data/uploads" || cfg.Log.Dir != "/data/logs" {
		t.Fatalf("absolute dirs should stay unchanged: %q %q", cfg.Upload.Dir, cfg.Log.Dir)
	}
	wantDSN := "file:" + filepath.Join(base, "db", "app.db") + "?cache=shared"
	if cfg.Database.DSN != wantDSN {
		t.Fatalf("file dsn = %q, want %q", cfg.Database.DSN, wantDSN)
	}
}

func TestResolveSQLiteDSNMemoryAndPostgresUntouched(t *testing.T) {
	base := "/www/wwwroot/dujiao-next"
	if got := resolveSQLiteDSN(base, ":memory:"); got != ":memory:" {
		t.Fatalf("memory dsn changed: %q", got)
	}
	if got := resolveSQLiteDSN(base, "file:mem?mode=memory&cache=shared"); got != "file:mem?mode=memory&cache=shared" {
		t.Fatalf("memory uri changed: %q", got)
	}
	cfg := &Config{Database: DatabaseConfig{Driver: "postgres", DSN: "host=127.0.0.1 dbname=dj"}}
	cfg.resolveRelativeStoragePaths(base)
	if cfg.Database.DSN != "host=127.0.0.1 dbname=dj" {
		t.Fatalf("postgres dsn changed: %q", cfg.Database.DSN)
	}
}