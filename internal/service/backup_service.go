package service

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"forum/internal/config"
)

// BackupFile describes one dump on disk.
type BackupFile struct {
	Name    string    `json:"name"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"mod_time"`
}

type dbConnInfo struct {
	User     string
	Password string
	Host     string
	Port     string
	Database string
}

var mysqlDSNPattern = regexp.MustCompile(`^(?:([^:@]+)(?::([^@]*))?@)?(?:tcp\(([^)]+)\))?/([^?]+)`)

// parseMySQLDSN extracts mysqldump connection details from a go-sql-driver DSN.
func parseMySQLDSN(dsn string) (dbConnInfo, error) {
	m := mysqlDSNPattern.FindStringSubmatch(dsn)
	if m == nil || m[4] == "" {
		return dbConnInfo{}, fmt.Errorf("无法解析 MySQL DSN")
	}
	info := dbConnInfo{User: m[1], Password: m[2], Database: m[4]}
	addr := m[3]
	if addr == "" {
		info.Host, info.Port = "127.0.0.1", "3306"
	} else if host, port, err := net.SplitHostPort(addr); err == nil {
		info.Host, info.Port = host, port
	} else {
		info.Host, info.Port = addr, "3306"
	}
	if info.Host == "" {
		info.Host = "127.0.0.1"
	}
	return info, nil
}

// BackupService periodically dumps the MySQL database to gzip files.
type BackupService struct {
	dir      string
	interval time.Duration
	keep     int
	conn     dbConnInfo
	logger   *slog.Logger
	mu       sync.Mutex
	dumpFn   func(context.Context, dbConnInfo, io.Writer) error
}

// NewBackupService validates the DSN and creates the backup directory.
func NewBackupService(cfg config.BackupConfig, dsn string, logger *slog.Logger) (*BackupService, error) {
	if logger == nil {
		logger = slog.Default()
	}
	conn, err := parseMySQLDSN(dsn)
	if err != nil {
		return nil, err
	}
	dir := cfg.Dir
	if dir == "" {
		dir = "backups"
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("create backup dir: %w", err)
	}
	interval := time.Duration(cfg.IntervalHours) * time.Hour
	if cfg.IntervalHours <= 0 {
		interval = 6 * time.Hour
	}
	keep := cfg.Keep
	if keep <= 0 {
		keep = 28
	}
	return &BackupService{
		dir:      abs,
		interval: interval,
		keep:     keep,
		conn:     conn,
		logger:   logger,
		dumpFn:   dumpMySQL,
	}, nil
}

// Start runs one baseline backup, then one every interval until ctx is done.
func (s *BackupService) Start(ctx context.Context) {
	go func() {
		s.runWithLog(ctx)
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.runWithLog(ctx)
			}
		}
	}()
}

func (s *BackupService) runWithLog(ctx context.Context) {
	file, err := s.RunBackup(ctx)
	if err != nil {
		s.logger.Error("database backup failed", "error", err)
		return
	}
	s.logger.Info("database backup created", "file", file.Name, "size", file.Size)
}

// RunBackup creates a new gzip dump and prunes old ones.
func (s *BackupService) RunBackup(ctx context.Context) (BackupFile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(s.dir, 0o750); err != nil {
		return BackupFile{}, err
	}
	ts := time.Now().Format("20060102-150405")
	name := "forum-" + ts + ".sql.gz"
	// 同一秒内多次备份时避免覆盖（Windows 上 Rename 到已存在目标会失败）
	for i := 2; ; i++ {
		if _, err := os.Stat(filepath.Join(s.dir, name)); os.IsNotExist(err) {
			break
		}
		name = fmt.Sprintf("forum-%s-%d.sql.gz", ts, i)
	}
	finalPath := filepath.Join(s.dir, name)
	tmpPath := filepath.Join(s.dir, "."+name+".tmp")

	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return BackupFile{}, err
	}
	gz := gzip.NewWriter(f)
	if err := s.dumpFn(ctx, s.conn, gz); err != nil {
		_ = gz.Close()
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return BackupFile{}, err
	}
	if err := gz.Close(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return BackupFile{}, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return BackupFile{}, err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return BackupFile{}, err
	}
	s.prune()
	info, err := os.Stat(finalPath)
	if err != nil {
		return BackupFile{}, err
	}
	return BackupFile{Name: name, Size: info.Size(), ModTime: info.ModTime()}, nil
}

// List returns backups newest first.
func (s *BackupService) List() ([]BackupFile, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []BackupFile{}, nil
		}
		return nil, err
	}
	files := make([]BackupFile, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "forum-") || !strings.HasSuffix(e.Name(), ".sql.gz") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, BackupFile{Name: e.Name(), Size: info.Size(), ModTime: info.ModTime()})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].ModTime.After(files[j].ModTime) })
	return files, nil
}

// Path resolves one backup name, rejecting traversal.
func (s *BackupService) Path(name string) (string, error) {
	if name == "" || name != filepath.Base(name) ||
		!strings.HasPrefix(name, "forum-") || !strings.HasSuffix(name, ".sql.gz") {
		return "", fmt.Errorf("非法备份文件名")
	}
	// 仅允许安全字符，防止响应头注入或平台特殊文件名
	for _, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.'
		if !ok {
			return "", fmt.Errorf("非法备份文件名")
		}
	}
	full := filepath.Join(s.dir, name)
	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		return "", fmt.Errorf("备份文件不存在")
	}
	return full, nil
}

func (s *BackupService) prune() {
	files, err := s.List()
	if err != nil || len(files) <= s.keep {
		return
	}
	for _, f := range files[s.keep:] {
		if err := os.Remove(filepath.Join(s.dir, f.Name)); err != nil {
			s.logger.Warn("remove old backup failed", "file", f.Name, "error", err)
		}
	}
}

func dumpMySQL(ctx context.Context, conn dbConnInfo, out io.Writer) error {
	if _, err := exec.LookPath("mysqldump"); err != nil {
		return fmt.Errorf("mysqldump 未安装（需要 mysql-client）")
	}
	args := []string{
		"--single-transaction",
		"--quick",
		"--no-tablespaces",
		"--routines",
		"--triggers",
		"--events",
		"--default-character-set=utf8mb4",
		"--host=" + conn.Host,
		"--port=" + conn.Port,
		"--user=" + conn.User,
		"--databases", conn.Database,
	}
	cmd := exec.CommandContext(ctx, "mysqldump", args...)
	cmd.Env = append(os.Environ(), "MYSQL_PWD="+conn.Password)
	var stderr bytes.Buffer
	cmd.Stdout = out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("mysqldump 失败: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
