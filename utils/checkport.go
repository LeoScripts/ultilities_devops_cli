package utils

import (
	"log"
	"net"
	"strings"
	"time"
)

func CheckPort(host, ports string) {
	red := "\033[31m"
	green := "\033[32m"
	reset := "\033[0m"
	openedMark := "\u2714"
	closedMark := "\u2716"

	portList := strings.Split(ports, ",")

	for _, port := range portList {
		timeout := time.Second
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), timeout)
		if err != nil {
			log.Printf("Port %s closed to host %s %s%s%s \n", port, host, red, closedMark, reset)
		}
		if conn != nil {
			log.Printf("Port %s opened to host %s %s%s%s \n", port, host, green, openedMark, reset)
			defer conn.Close()
		}
	}
}
