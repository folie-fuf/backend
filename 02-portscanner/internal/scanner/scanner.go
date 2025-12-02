package scanner

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

type Result struct {
	Port    int
	Open    bool
	Service string
	Banner  string
}

func getPorts(portsStr string) []int {
	var ports []int

	// несколько портов через запятую
	if strings.Contains(portsStr, ",") {
		parts := strings.Split(portsStr, ",")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			port, err := strconv.Atoi(p)
			if err == nil {
				ports = append(ports, port)
			}
		}
		return ports
	}

	// диапазон портов
	if strings.Contains(portsStr, "-") {
		parts := strings.Split(portsStr, "-")
		if len(parts) == 2 {
			start, err1 := strconv.Atoi(parts[0])
			end, err2 := strconv.Atoi(parts[1])
			if err1 == nil && err2 == nil && start <= end {
				for port := start; port <= end; port++ {
					ports = append(ports, port)
				}
			}
		}
		return ports
	}

	// один порт
	port, err := strconv.Atoi(portsStr)
	if err == nil {
		ports = append(ports, port)
	}

	return ports
}

func checkPort(host string, port int, timeout int, getBanner bool) Result {
	result := Result{
		Port:    port,
		Open:    false,
		Service: "Unknown",
		Banner:  "",
	}

	//  подключиться
	address := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.DialTimeout("tcp", address, time.Duration(timeout)*time.Millisecond)
	if err != nil {
		return result
	}
	defer conn.Close()

	result.Open = true
	result.Service = getServiceName(port)

	if getBanner {
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		buffer := make([]byte, 256)
		n, _ := conn.Read(buffer)
		if n > 0 {
			banner := strings.TrimSpace(string(buffer[:n]))
			// Обрезаем длинный баннер
			if len(banner) > 100 {
				banner = banner[:100] + "..."
			}
			result.Banner = banner
		}
	}

	return result
}

func getServiceName(port int) string {
	switch port {
	case 21:
		return "FTP"
	case 22:
		return "SSH"
	case 23:
		return "Telnet"
	case 25:
		return "SMTP"
	case 53:
		return "DNS"
	case 80:
		return "HTTP"
	case 110:
		return "POP3"
	case 143:
		return "IMAP"
	case 443:
		return "HTTPS"
	case 993:
		return "IMAPS"
	case 995:
		return "POP3S"
	case 3306:
		return "MySQL"
	case 3389:
		return "RDP"
	case 5432:
		return "PostgreSQL"
	default:
		return "Unknown"
	}
}

func Scan(host string, portsStr string, timeout int, workers int, getBanner bool) []Result {
	ports := getPorts(portsStr)
	fmt.Printf("Проверяем %d портов...\n", len(ports))
	
	var results []Result
	resultChan := make(chan Result, len(ports))

	for _, port := range ports {
		go func(p int) {
			result := checkPort(host, p, timeout, getBanner)
			resultChan <- result
		}(port)
	}

	// сбор результатов
	for i := 0; i < len(ports); i++ {
		result := <-resultChan
		if result.Open {
			results = append(results, result)
		}
	}

	return results
}