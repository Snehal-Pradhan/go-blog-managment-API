package file

import (
	"os"
	"path/filepath"
)

func IsNotExistMkDir(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return os.MkdirAll(path, os.ModePerm)
	}
	return nil
}

func MustOpen(fileName, filePath string) (*os.File, error) {
	dir := filepath.Dir(filepath.Join(filePath, fileName))
	if err := IsNotExistMkDir(dir); err != nil {
		return nil, err
	}
	return os.OpenFile(filepath.Join(filePath, fileName), os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
}

func CheckNotExist(src string) bool {
	_, err := os.Stat(src)
	return os.IsNotExist(err)
}

func CheckPermission(src string) bool {
	_, err := os.Stat(src)
	return os.IsPermission(err)
}

func Open(name string, flag int, perm os.FileMode) (*os.File, error) {
	return os.OpenFile(name, flag, perm)
}


