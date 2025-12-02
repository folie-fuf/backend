# перекомпилируем
go build -o portscanner main.go

# тестируем с увеличенным таймаутом
./portscanner -host example.com -p 80,443,22 -t 2000

# тестируем с баннерами
./portscanner -host example.com -p 80,443,22 -banner -t 2000 -workers 100

# тестируем с google.com (у них точно работают порты)
./portscanner -host google.com -p 80,443 -banner -t 3000