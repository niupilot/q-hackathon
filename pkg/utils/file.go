package utils

import (
	"os"
	"path/filepath"
)

func EnsureDir(dirPath string) error {
	return os.MkdirAll(dirPath, 0755)
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func GetFileExt(path string) string {
	return filepath.Ext(path)
}
