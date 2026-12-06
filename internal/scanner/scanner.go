package scanner

import (
	"net"
	"strconv"
	"sync"
	"time"
)

const (
	dialNetworkTCP = "tcp"
	maxPort        = 65536
	minPort        = 1
)

type DialResult struct {
	Port int
	Open bool
}

func Run(host string, top int, timeout int) ([]DialResult, time.Duration) {
	start := time.Now()
	results := scan(host, top, (time.Second * time.Duration(timeout)))

	return results, time.Since(start)
}

func scan(host string, topPort int, timeout time.Duration) []DialResult {
	results := make([]DialResult, maxPort)
	sem := make(chan struct{}, 500)
	topPort = validTopPort(topPort)

	var wg sync.WaitGroup
	for port := minPort; port <= topPort; port++ {
		sem <- struct{}{}

		wg.Go(func() {
			defer func() { <-sem }()
			results[port-1] = probePort(host, port, timeout)
		})
	}
	wg.Wait()

	return results
}

func probePort(host string, port int, timeout time.Duration) DialResult {
	addr := net.JoinHostPort(host, strconv.Itoa(port))

	conn, err := net.DialTimeout(dialNetworkTCP, addr, timeout)
	open := err == nil
	if open {
		conn.Close()
	}

	return DialResult{Port: port, Open: open}
}

func validTopPort(topPort int) int {
	if topPort == 0 {
		return maxPort
	}

	if topPort >= 1 && topPort <= maxPort {
		return topPort
	}

	return 0
}
