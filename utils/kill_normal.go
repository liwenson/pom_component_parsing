//go:build !windows

package utils

import (
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

// KillProcessGroup 终止指定进程ID对应的整个进程组
func KillProcessGroup(pid int) error {
	if err := syscall.Kill(-pid, syscall.SIGKILL); err != nil {
		return fmt.Errorf("failed to kill process group %d: %w", pid, err)
	}
	return nil
}

// SetPGid 设置进程组ID属性
func SetPGid(c *exec.Cmd) {
	if c.SysProcAttr == nil {
		c.SysProcAttr = &syscall.SysProcAttr{}
	}
	c.SysProcAttr.Setpgid = true
}

// SendSignalToGroup 向进程组发送信号
func SendSignalToGroup(pid int, sig syscall.Signal) error {
	if err := syscall.Kill(-pid, sig); err != nil {
		return fmt.Errorf("failed to send signal %v to process group %d: %w", sig, pid, err)
	}
	return nil
}

// GracefullyKillGroup 优雅终止进程组
func GracefullyKillGroup(pid int, timeout int) error {
	if err := SendSignalToGroup(pid, syscall.SIGTERM); err != nil {
		return fmt.Errorf("failed to send SIGTERM to group %d: %w", pid, err)
	}

	exists := func(pid int) bool {
		return syscall.Kill(pid, 0) == nil
	}

	for i := 0; i < timeout; i++ {
		if !exists(pid) {
			return nil
		}
		time.Sleep(time.Second) // 修复：使用time包代替syscall.Sleep
	}

	return KillProcessGroup(pid)
}

// IsProcessExists 检查进程是否存在
func IsProcessExists(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

// GetProcessGroup 获取进程组ID
func GetProcessGroup(pid int) (int, error) {
	pgid, err := syscall.Getpgid(pid)
	if err != nil {
		return 0, fmt.Errorf("failed to get pgid for %d: %w", pid, err)
	}
	return pgid, nil
}
