package handler

import (
	"bytes"
	"mime/multipart"
	"net/textproto"
	"testing"
)

func makeFileHeader(t *testing.T, filename, contentType string, content []byte) *multipart.FileHeader {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="file"; filename="`+filename+`"`)
	h.Set("Content-Type", contentType)
	part, err := mw.CreatePart(h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	reader := multipart.NewReader(&buf, mw.Boundary())
	form, err := reader.ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	return form.File["file"][0]
}

func TestDetectImageExtByMagicBytes(t *testing.T) {
	cases := []struct {
		name    string
		ctype   string
		content []byte
		want    string
		wantErr bool
	}{
		{"png", "image/png", append([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, make([]byte, 32)...), ".png", false},
		{"jpeg", "image/jpeg", append([]byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00}, make([]byte, 32)...), ".jpg", false},
		{"gif", "image/gif", append([]byte("GIF89a"), make([]byte, 32)...), ".gif", false},
		{"webp", "image/webp", append([]byte("RIFF\x24\x00\x00\x00WEBPVP8 "), make([]byte, 32)...), ".webp", false},
		// 客户端谎报 image/png，但内容是 HTML，必须拒绝（防存储型 XSS/伪装文件）
		{"html-as-png", "image/png", []byte("<html><script>alert(1)</script></html>"), "", true},
		// 文本/PHP 伪装
		{"php-as-jpg", "image/jpeg", []byte("<?php echo 1; ?>"), "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fh := makeFileHeader(t, tc.name, tc.ctype, tc.content)
			got, err := detectImageExt(fh)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got ext %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("ext = %q, want %q", got, tc.want)
			}
		})
	}
}
