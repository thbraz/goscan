package scanner

import (
	"net"
	"strconv"
	"sync"
	"time"
)

const (
	dialNetworkTCP = "tcp"
	maxPort = 65536
	minPort = 1
)

type DialResult struct {
	Port int
	Open bool
}

func Run(host string, top int) ([]DialResult, float64) {
	start := time.Now()
	results := scan(host, top)
	end := time.Now()
	
	return results, end.Sub(start).Seconds()
}

func scan(host string, topPort int) []DialResult {
	results := make([]DialResult, maxPort)
	sem := make(chan struct{}, 500)
	topPort = validTopPort(topPort)

	var wg sync.WaitGroup
	for port := minPort; port <= topPort; port++ {
		sem <- struct{}{}
		
		wg.Go(func() {
			defer func() { <-sem }()
			results[port-1] = probePort(host, port)
		})
	}
	wg.Wait()

	return results
}

func probePort(host string, port int) DialResult {
	addr := net.JoinHostPort(host, strconv.Itoa(port))

	conn, err := net.Dial(dialNetworkTCP, addr)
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