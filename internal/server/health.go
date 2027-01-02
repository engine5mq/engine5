package server

import (
	"engine5/internal/common"
	"fmt"
	"net"
	"strconv"
	"time"
)

// HealthCheck, bu makinedeki broker'ın portunu dinleyip dinlemediğini kontrol
// eder. Yalnızca TCP bağlantısı açar; TLS ve auth ayarlarından bağımsızdır.
func HealthCheck() error {
	return checkPort(common.GetServerConfig().Port)
}

func checkPort(port int) error {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("localhost", strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		return fmt.Errorf("broker is not reachable: %w", err)
	}
	return conn.Close()
}
