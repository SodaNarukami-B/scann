package ports

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

type portReport struct {
	Port   int
	State  bool
	Banner string
}

func isAlive(target string) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(target, "80"), time.Second*2)
	if err == nil {
		conn.Close()
		return true
	}

	if strings.Contains(err.Error(), "connect: connection refused") {
		return true
	}
	return false
}

func Scan(ports []int, base string, threads int, timeout uint) ([]portReport, error) {
	// tcp ping
	if isAlive(base) == false {
		return nil, errors.New("Error: host is down")
	}

	result := make([]portReport, 0, len(ports))
	channel := make(chan portReport)
	limit := make(chan struct{}, threads)
	var wg sync.WaitGroup

	go func() {
		for _, port := range ports {
			wg.Add(1)
			limit <- struct{}{}
			go func(p int) {
				defer wg.Done()
				defer func() { <-limit }()

				conn, err := net.DialTimeout("tcp", net.JoinHostPort(base, fmt.Sprintf("%d", port)), time.Millisecond*time.Duration(timeout))
				var banner string
				if err == nil {
					conn.SetReadDeadline(time.Now().Add(time.Millisecond * 500))
					buffer := make([]byte, 256)
					n, _ := conn.Read(buffer)
					if n > 0 {
						banner = strings.TrimSpace(string(buffer[:n]))
					}

					conn.Close()
				}
				channel <- portReport{
					port,
					err == nil,
					banner,
				}
			}(port)
		}
		wg.Wait()
		close(channel)
	}()

	for report := range channel {
		result = append(result, report)
	}

	return result, nil
}
