package helper

import (
	"strings"
	"testing"
)

func TestCheckOnline(t *testing.T) {
	ip := "hypixel.net"
	result := CheckOnline(ip)
	if result == "" {
		t.Errorf("Erwartete eine Antwort, erhielt leeren String")
	}
	if !strings.Contains(result, "online") && !strings.Contains(result, "offline") {
		t.Errorf("Antwort sollte Status enthalten, erhielt: %s", result)
	}
}

func TestCheckPlayerOnline(t *testing.T) {
	ip := "hypixel.net"
	result := CheckPlayerOnline(ip)
	if result == "" {
		t.Errorf("Erwartete eine Antwort, erhielt leeren String")
	}
}
