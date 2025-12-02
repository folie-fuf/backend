package scanner

import "testing"

func TestGetPorts(t *testing.T) {
	// тест одиночного порта
	ports := getPorts("80")
	if len(ports) != 1 || ports[0] != 80 {
		t.Error("тест одиночного порта не прошел")
	}

	// тест нескольких портов
	ports = getPorts("22,80,443")
	if len(ports) != 3 {
		t.Error("тест нескольких портов не прошел")
	}

	// тест диапазона портов
	ports = getPorts("1-3")
	if len(ports) != 3 {
		t.Error("тест диапазона портов не прошел")
	}
}

func TestGetService(t *testing.T) {
	if getService(22) != "SSH" {
		t.Error("тест сервиса SSH не прошел")
	}
	if getService(80) != "HTTP" {
		t.Error("тест сервиса HTTP не прошел")
	}
	if getService(9999) != "Unknown" {
		t.Error("тест неизвестного сервиса не прошел")
	}
}