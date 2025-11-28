package main

import (
	"flag"
	_ "fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golearn/helper"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

// help
var commands = []*discordgo.ApplicationCommand{
	{
		Name:        "status",
		Description: "Prüft den Status eines Minecraft-Servers",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "server-ip",
				Description: "The server address",
				Required:    true,
			},
		},
	},
	{
		Name:        "playercount",
		Description: "Checks the Playercount of online player",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "server-address",
				Description: "The server address",
				Required:    true,
			},
		},
	},
}
var commandHandlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){
	"status": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		options := i.ApplicationCommandData().Options
		optionMap := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(options))
		for _, opt := range options {
			optionMap[opt.Name] = opt
		}
		ip := "hypixel.net"
		if opt, ok := optionMap["server-ip"]; ok {
			ip = opt.StringValue()
		}
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		})
		message := helper.CheckOnline(ip)
		s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: &message,
		})
	},
	"playercount": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		options := i.ApplicationCommandData().Options
		optionMap := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(options))
		for _, opt := range options {
			optionMap[opt.Name] = opt
		}
		ip := "hypixel.net"
		if opt, ok := optionMap["server-address"]; ok {
			ip = opt.StringValue()
		}
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		})
		message := helper.CheckPlayerOnline(ip)
		log.Println(message)
		_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: &message,
		})
		if err != nil {
			return
		}
	},
}

// 2. Zugriff auf Variable
func main() {
	testMode := flag.Bool("test", false, "Test mode")

	err := godotenv.Load()
	if err != nil {
		log.Println("Info: Keine .env Datei gefunden, nutze Umgebungsvariablen.")
	}

	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		log.Fatal("Fehler: DISCORD_TOKEN ist nicht gesetzt.")
		token = os.Getenv("DISCORD_TOKEN")

	}
	flag.Parse()
	s, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("Fehler beim Erstellen der Session: %v", err)
	}
	s.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if h, ok := commandHandlers[i.ApplicationCommandData().Name]; ok {
			h(s, i)
		}
	})
	if err := s.Open(); err != nil {
		log.Fatalf("Konnte Verbindung nicht öffnen: %v", err)
	}
	defer s.Close()
	log.Println("Bot ist eingeloggt als", s.State.User.String())
	log.Println("Registriere Befehle...")
	registeredCommands := make([]*discordgo.ApplicationCommand, len(commands))
	for i, v := range commands {
		cmd, err := s.ApplicationCommandCreate(s.State.User.ID, "", v)
		if err != nil {
			log.Panicf("Konnte Befehl '%v' nicht registrieren: %v", v.Name, err)
		}
		registeredCommands[i] = cmd
	}
	log.Println("Alle Befehle erfolgreich registriert!")
	stop := make(chan os.Signal, 1)
	if *testMode {
		log.Println("⚠️ TESTMODUS AKTIV: Der Bot wird sich in 10 Sekunden selbst beenden.")
		go func() {
			time.Sleep(10 * time.Second)
			log.Println("✅ Testmodus: 10 Sekunden sind um. Verbindung war erfolgreich. Beende Prozess.")
			// Wir simulieren ein SIGINT (wie STRG+C), damit der Code unten sauber aufräumt
			stop <- os.Interrupt
		}()
	}
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	log.Println("Fahre herunter und lösche Befehle...")
	for _, v := range registeredCommands {
		err := s.ApplicationCommandDelete(s.State.User.ID, "", v.ID)
		if err != nil {
			log.Printf("Konnte Befehl '%v' nicht löschen: %v", v.Name, err)
		}
	}
	log.Println("Bot erfolgreich beendet.")
}
