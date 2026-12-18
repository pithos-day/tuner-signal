package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseSignalFile(t *testing.T) {
	locked, cn, err := parseSignalFile("locked=1 cn=21.40\n")
	if err != nil || !locked || cn == nil || *cn != 21.4 {
		t.Fatalf("locked 21.4 のはず: %v %v %v", locked, cn, err)
	}
	// ロックの状態を返さないドライバーでは cn だけになる
	locked, cn, err = parseSignalFile("cn=18.05\n")
	if err != nil || !locked || cn == nil || *cn != 18.05 {
		t.Fatalf("cn だけならロックしている扱い: %v %v %v", locked, cn, err)
	}
	for _, s := range []string{"locked=0 cn=3.20\n", "locked=0\n", "locked=1\n", "\n", ""} {
		locked, cn, err = parseSignalFile(s)
		if err != nil || locked || cn != nil {
			t.Errorf("%q は C/N なし: %v %v %v", s, locked, cn, err)
		}
	}
	for _, bad := range []string{"locked=1 cn=inf", "locked=1 cn=NaN", "cn=abc", "locked=yes cn=20", "garbage"} {
		if _, _, err := parseSignalFile(bad); err == nil {
			t.Errorf("%q はエラーのはず", bad)
		}
	}
}

func TestFileReader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "PX-T1")
	now := time.Now()
	r := fileReader{path: path, now: func() time.Time { return now }}

	// 受信していなければファイルがない
	locked, cn, err := r.read(context.Background())
	if err != nil || locked || cn != nil {
		t.Fatalf("ファイルがなければ C/N なし: %v %v %v", locked, cn, err)
	}

	if err := os.WriteFile(path, []byte("locked=1 cn=27.50\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	locked, cn, err = r.read(context.Background())
	if err != nil || !locked || cn == nil || *cn != 27.5 {
		t.Fatalf("書かれたばかりなら読む: %v %v %v", locked, cn, err)
	}

	// 受信が止まって残ったファイルは使わない
	now = now.Add(fileStale + time.Second)
	locked, cn, err = r.read(context.Background())
	if err != nil || locked || cn != nil {
		t.Fatalf("古いファイルは C/N なし: %v %v %v", locked, cn, err)
	}
}
