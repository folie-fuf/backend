package main

import (
	"flag"
	"fmt"
	"os"
	"02-portscanner/internal/scanner"
)

func main() {
	host := flag.String("host", "", "целевой хост")
	ports := flag.String("p", "", "порты например 80 или 1-1000 или 22,80,443")
	timeout := flag.Int("t", 1000, "таймаут в мс")
	workers := flag.Int("workers", 100, "число воркеров")
	banner := flag.Bool("banner", false, "получить баннеры")
	
	flag.Parse()

	if *host == "" || *ports == "" {
		fmt.Println("ошибка: нужны параметры -host и -p")
		os.Exit(1)
	}

	fmt.Printf("сканируем хост %s порты %s...\n", *host, *ports)
	
	results := scanner.Scan(*host, *ports, *timeout, *workers, *banner)

	fmt.Printf("найдено открытых портов: %d\n", len(results))
	
	for _, r := range results {
		if *banner {
			fmt.Printf("%d/tcp open %s %s\n", r.Port, r.Service, r.Banner)
		} else {
			fmt.Printf("%d/tcp open\n", r.Port)
		}
	}
}