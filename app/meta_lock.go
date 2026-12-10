package app

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

var metaLockFile *os.File

// acquireMetaLock 对 meta.db 对应的锁文件加独占非阻塞 flock，防止多个进程同时打开同一份 meta.db。
// 进程正常退出或被 kill -9 时，内核会自动释放该文件锁。
func acquireMetaLock(metaPath string) error {
	lockPath := metaPath + ".lock"
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("open meta lock %q: %w", lockPath, err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return fmt.Errorf("meta.db 已被其他进程占用，禁止重复启动（锁文件：%s）", lockPath)
		}
		return fmt.Errorf("lock meta %q: %w", lockPath, err)
	}
	metaLockFile = f
	return nil
}

func releaseMetaLock() {
	if metaLockFile == nil {
		return
	}
	_ = syscall.Flock(int(metaLockFile.Fd()), syscall.LOCK_UN)
	_ = metaLockFile.Close()
	metaLockFile = nil
}
