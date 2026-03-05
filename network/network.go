package network

import (
	"net"
	"strings"
	"sync"
	"time"
)

type hostReport struct {
	Host  string
	State bool
}

func SetUpHosts(host string, lastOtcetEnd int) []string {
	var result []string

	ip := net.ParseIP(host)
	if ip == nil {
		return nil
	}

	currentIP := make(net.IP, len(ip))
	copy(currentIP, ip)

	for i := 0; i < lastOtcetEnd; i++ {
		currentIP[15] = byte(i)
		result = append(result, currentIP.String())
	}

	return result
}

func ScanNetwork(hosts []string, threads int, timeout uint) []*hostReport {
	var wg sync.WaitGroup
	results := make([]*hostReport, 0)
	limit := make(chan struct{}, threads)

	channel := make(chan hostReport)

	go func() {
		for _, host := range hosts {
			limit <- struct{}{}
			wg.Add(1)
			go func(host string) {
				defer wg.Done()
				defer func() { <-limit }()

				conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, "80"), time.Millisecond*time.Duration(timeout))
				if err == nil {
					conn.Close()
					channel <- hostReport{host, true}
					return
				} else if strings.Contains(err.Error(), "connect: connection refused") == true {
					channel <- hostReport{host, true}
					return
				}
				channel <- hostReport{host, false}
			}(host)
		}
		wg.Wait()
		close(channel)
	}()

	for report := range channel {
		results = append(results, &report)
	}

	return results
}
