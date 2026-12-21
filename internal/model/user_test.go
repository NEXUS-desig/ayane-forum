package model

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUserMarshalHidesEmailUnlessSelf(t *testing.T) {
	u := &User{ID: 1, Username: "alice", Email: "alice@example.com", Nickname: "Alice"}

	// 他人视角（默认）：不得出现 email
	b, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "email") || strings.Contains(string(b), "alice@example.com") {
		t.Fatalf("public user JSON leaked email: %s", b)
	}
	if !strings.Contains(string(b), `"username":"alice"`) {
		t.Fatalf("public user JSON missing username: %s", b)
	}

	// 本人视角：保留 email 字段，兼容既有 /profile、/login、/register 响应
	u.Self = true
	b, err = json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"email":"alice@example.com"`) {
		t.Fatalf("self user JSON missing email: %s", b)
	}

	// 值拷贝（用于 slice/数组）同样生效
	u.Self = false
	cp := *u
	b, _ = json.Marshal(cp)
	if strings.Contains(string(b), "alice@example.com") {
		t.Fatalf("copied public user leaked email: %s", b)
	}
}
