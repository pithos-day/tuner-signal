package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

// fileStale より前に書かれたファイルは、受信が終わったあとの残りとして扱う（書く側は 1 秒おきに書く）
const fileStale = 3 * time.Second

// fileReader は、受信しているプロセスが書くファイルを読む。
// デバイスを 1 つのプロセスしか開けないチューナー（px4_drv など）は、受信中に外から C/N を読めないので、
// 受信しているプロセス（patches/recpt1-signal-file.patch を当てた recpt1）に書かせる。
// 中身は 1 行で "locked=1 cn=21.40"。locked がなければ cn があるかで判断する
type fileReader struct {
	path string
	now  func() time.Time
}

func (f fileReader) read(context.Context) (bool, *float64, error) {
	info, err := os.Stat(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		// 受信していない
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}
	if f.now().Sub(info.ModTime()) > fileStale {
		return false, nil, nil
	}
	b, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}
	return parseSignalFile(string(b))
}

func parseSignalFile(s string) (bool, *float64, error) {
	var locked, hasLocked bool
	var cn *float64
	for field := range strings.FieldsSeq(s) {
		key, value, ok := strings.Cut(field, "=")
		if !ok {
			return false, nil, fmt.Errorf("書き方が正しくありません: %q", strings.TrimSpace(s))
		}
		switch key {
		case "locked":
			if value != "0" && value != "1" {
				return false, nil, fmt.Errorf("locked は 0 か 1 です: %q", value)
			}
			locked, hasLocked = value == "1", true
		case "cn":
			v, err := strconv.ParseFloat(value, 64)
			// 無限大や NaN は JSON にできない
			if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
				return false, nil, fmt.Errorf("cn が数値ではありません: %q", value)
			}
			cn = &v
		}
	}
	if !hasLocked {
		locked = cn != nil
	}
	if !locked || cn == nil {
		return false, nil, nil
	}
	return true, cn, nil
}
