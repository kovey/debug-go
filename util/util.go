// Package util
package util

import (
	"os"
	"path/filepath"
	"runtime"
)

const (
	Unit_Second int64 = 1
	Unit_Minute int64 = 60 * Unit_Second
	Unit_Hour   int64 = 60 * Unit_Minute
	Unit_Day    int64 = 24 * Unit_Hour
)

func RunDir() string {
	exe, err := os.Executable()
	if err != nil {
		exe = os.Args[0]
	}

	dir, err := filepath.Abs(filepath.Dir(exe))
	if err != nil {
		panic("get run path error")
	}

	return filepath.ToSlash(dir)
}

func IsFile(file string) bool {
	info, err := os.Stat(file)
	if err != nil {
		return false
	}
	return info.Mode().IsRegular()
}

func CurrentDir() string {
	_, file, _, ok := runtime.Caller(1)
	if !ok || file == "" {
		return ""
	}

	dir := filepath.Dir(file)
	abs, err := filepath.Abs(dir)
	if err != nil {
		return dir
	}
	return abs
}
