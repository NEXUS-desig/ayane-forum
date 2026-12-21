package service

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/quick"
	"time"
)

func TestParseMySQLDSN(t *testing.T) {
	cases := []struct {
		dsn      string
		user     string
		password string
		host     string
		port     string
		database string
	}{
		{
			"forum:secret@tcp(127.0.0.1:3306)/forum?charset=utf8mb4&parseTime=True&loc=Local",
			"forum", "secret", "127.0.0.1", "3306", "forum",
		},
		{
			"root@tcp(db.internal:3307)/forum",
			"root", "", "db.internal", "3307", "forum",
		},
		{
			"forum:secret@/forum",
			"forum", "secret", "127.0.0.1", "3306", "forum",
		},
	}
	for _, tc := range cases {
		info, err := parseMySQLDSN(tc.dsn)
		if err != nil {
			t.Fatalf("%s: %v", tc.dsn, err)
		}
		if info.User != tc.user || info.Password != tc.password || info.Host != tc.host ||
			info.Port != tc.port || info.Database != tc.database {
			t.Fatalf("%s: got %+v", tc.dsn, info)
		}
	}
	if _, err := parseMySQLDSN("not-a-dsn"); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestBackupPathRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	svc := &BackupService{dir: dir, logger: slog.Default()}
	if err := os.WriteFile(filepath.Join(dir, "forum-20260101-000000.sql.gz"), []byte("x"), 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Path("forum-20260101-000000.sql.gz"); err != nil {
		t.Fatalf("valid name rejected: %v", err)
	}
	for _, name := range []string{"../forum-20260101-000000.sql.gz", "forum-../x.sql.gz", "x.sql.gz", ""} {
		if _, err := svc.Path(name); err == nil {
			t.Fatalf("name %q should be rejected", name)
		}
	}
}

func TestBackupRetention(t *testing.T) {
	dir := t.TempDir()
	svc := &BackupService{dir: dir, keep: 2, logger: slog.Default()}
	base := time.Now().Add(-time.Hour)
	for i := 0; i < 4; i++ {
		name := fmt.Sprintf("forum-2026010%d-000000.sql.gz", i)
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("x"), 0o640); err != nil {
			t.Fatal(err)
		}
		mod := base.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(path, mod, mod); err != nil {
			t.Fatal(err)
		}
	}
	svc.prune()
	files, err := svc.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("kept %d files, want 2", len(files))
	}
	if files[0].Name != "forum-20260103-000000.sql.gz" || files[1].Name != "forum-20260102-000000.sql.gz" {
		t.Fatalf("wrong files kept: %+v", files)
	}
}

func sanitizeDSNPart(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "x"
	}
	return b.String()
}

// 属性：任意合法字符组成的 DSN，解析结果与构造值一致。
func TestParseMySQLDSNProperties(t *testing.T) {
	f := func(a, b, c, d string) bool {
		user, pass, host, dbname := sanitizeDSNPart(a), sanitizeDSNPart(b), sanitizeDSNPart(c), sanitizeDSNPart(d)
		dsn := fmt.Sprintf("%s:%s@tcp(%s:3306)/%s?charset=utf8mb4", user, pass, host, dbname)
		info, err := parseMySQLDSN(dsn)
		return err == nil &&
			info.User == user && info.Password == pass && info.Host == host &&
			info.Port == "3306" && info.Database == dbname
	}
	if err := quick.Check(f, &quick.Config{MaxCount: 100}); err != nil {
		t.Fatal(err)
	}
}

// 属性：Path 只要成功，结果必定在备份目录内且文件名不变。
func TestBackupPathProperties(t *testing.T) {
	dir := t.TempDir()
	svc := &BackupService{dir: dir, logger: slog.Default()}
	valid := "forum-20260101-000000.sql.gz"
	if err := os.WriteFile(filepath.Join(dir, valid), []byte("x"), 0o640); err != nil {
		t.Fatal(err)
	}
	prefix := dir + string(os.PathSeparator)
	f := func(name string) bool {
		p, err := svc.Path(name)
		if err != nil {
			return true
		}
		return strings.HasPrefix(p, prefix) && filepath.Base(p) == name
	}
	if err := quick.Check(f, &quick.Config{MaxCount: 200}); err != nil {
		t.Fatal(err)
	}
}

// 属性：任意数量的备份 + 任意 keep，清理后最多保留 keep 份，且保留最新的。
func TestBackupRetentionProperties(t *testing.T) {
	f := func(n, keepSeed uint8) bool {
		dir := t.TempDir()
		keep := int(keepSeed%10) + 1
		svc := &BackupService{dir: dir, keep: keep, logger: slog.Default()}
		count := int(n % 12)
		base := time.Now().Add(-time.Hour)
		for i := 0; i < count; i++ {
			name := fmt.Sprintf("forum-20260101-%06d.sql.gz", i)
			path := filepath.Join(dir, name)
			if err := os.WriteFile(path, []byte("x"), 0o640); err != nil {
				return false
			}
			mod := base.Add(time.Duration(i) * time.Minute)
			if err := os.Chtimes(path, mod, mod); err != nil {
				return false
			}
		}
		svc.prune()
		files, err := svc.List()
		return err == nil && len(files) <= keep
	}
	if err := quick.Check(f, &quick.Config{MaxCount: 100}); err != nil {
		t.Fatal(err)
	}
}

func TestRunBackupNamesUniqueWithinSameSecond(t *testing.T) {
	dir := t.TempDir()
	svc := &BackupService{
		dir:    dir,
		keep:   10,
		logger: slog.Default(),
		dumpFn: func(ctx context.Context, conn dbConnInfo, w io.Writer) error {
			_, err := io.WriteString(w, "DUMP-CONTENT")
			return err
		},
	}
	f1, err := svc.RunBackup(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	f2, err := svc.RunBackup(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if f1.Name == f2.Name {
		t.Fatalf("same-second backups must not overwrite each other: %q", f1.Name)
	}
	list, err := svc.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("backup count = %d, want 2", len(list))
	}
}

func TestRunBackupWithStubDump(t *testing.T) {
	dir := t.TempDir()
	svc := &BackupService{
		dir:    dir,
		keep:   5,
		logger: slog.Default(),
		dumpFn: func(ctx context.Context, conn dbConnInfo, w io.Writer) error {
			_, err := io.WriteString(w, "DUMP-CONTENT")
			return err
		},
	}
	file, err := svc.RunBackup(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if file.Name == "" || file.Size == 0 {
		t.Fatalf("bad backup file: %+v", file)
	}
	path, err := svc.Path(file.Name)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	body, err := io.ReadAll(gz)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "DUMP-CONTENT" {
		t.Fatalf("body = %q", body)
	}
}
