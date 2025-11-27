package helper

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type serverStatus struct {
	Online bool `json:"online"`
}
type DeepServerStatus struct {
	Online  bool `json:"online"`
	Players struct {
		POnline int `json:"online"`
	} `json:"players"`
}

func CheckOnline(ip string) string {
	addr := "https://api.mcsrvstat.us/3/" + ip
	log.Println("Checking online ", addr)
	resp, err := http.Get("https://api.mcsrvstat.us/3/" + ip)
	log.Println(ip)
	if err != nil {
		log.Println("API-Fehler:", err)
		return "Fehler: Konnte den Server-Status nicht abrufen."
	}
	defer resp.Body.Close()

	var s DeepServerStatus
	if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
		log.Println("JSON-Decode-Fehler:", err)
		return "Fehler: Server-Antwort konnte nicht gelesen werden."
	}

	if s.Online {
		return fmt.Sprintf("Der Server **%s** ist online! ✅", ip)
	} else {
		return fmt.Sprintf("Der Server **%s** ist offline. ❌", ip)
	}
}

func CheckPlayerOnline(ip string) string {
	addr := "https://api.mcsrvstat.us/3/" + ip
	log.Println("Checking online ", addr)
	resp, err := http.Get("https://api.mcsrvstat.us/3/" + ip)
	log.Println(ip)
	if err != nil {
		log.Println("API-Fehler:", err)
		return "Fehler: Konnte den Server-Status nicht abrufen."
	}
	defer resp.Body.Close()

	var s DeepServerStatus
	if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
		log.Println("JSON-Decode-Fehler:", err)
		return "Fehler: Server-Antwort konnte nicht gelesen werden."
	}
	log.Println(s.Players.POnline)
	if s.Players.POnline > 0 {
		return fmt.Sprintf("Auf dem Server **%s** sind **%d** Spieler test push", ip, s.Players.POnline)
	} else {
		return fmt.Sprintf("Auf dem Server **%s** sind keine Spieler", ip)
	}
}
