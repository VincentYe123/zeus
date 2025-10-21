package net

import (
	"os"
	"strings"

	"github.com/pkg/errors"
)

// GetHostname 获取主机名称
func GetHostname() (string, error) {
	hostName, err := os.Hostname()
	if err != nil {
		return "", err
	}

	// For linux, the hostname is read from file /proc/sys/kernel/hostname directly
	hostName = strings.TrimSpace(hostName)
	if hostName == "" {
		return "", errors.New("empty hostname is invalid")
	}
	return strings.ToLower(hostName), nil
}
