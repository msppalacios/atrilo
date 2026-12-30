package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"atrilo/internal/api"
	"atrilo/internal/voice"
)

// A desktop app's menu asks over the same pipe that keeps this server alive, so
// nothing on the network can. Each line is one command; each is answered with
// how things stand.
func answerMenu(commands <-chan string, out io.Writer, data string, s *api.Server, phone api.Phone, worker *voice.Worker) {
	easy := filepath.Join(data, "easy")
	_, err := os.Stat(easy)
	worker.Easy.Store(err == nil)
	for command := range commands {
		switch command {
		case "reach on", "reach off":
			if err := phone.Set(command == "reach on"); err != nil {
				log.Printf("phone address: %v", err)
			}
		case "easy on", "easy off":
			on := command == "easy on"
			if on {
				err = os.WriteFile(easy, nil, 0o600)
			} else if err = os.Remove(easy); os.IsNotExist(err) {
				err = nil
			}
			if err != nil {
				log.Printf("go easy: %v", err)
			}
			worker.Easy.Store(on)
			// The voice starts again, as asked, with the next sentence.
			worker.Close()
		case "pause":
			s.Pause()
		}
		state, err := json.Marshal(map[string]any{"now": s.Now(), "reach": reachState(phone), "easy": worker.Easy.Load()})
		if err != nil {
			continue
		}
		fmt.Fprintf(out, "menu %s\n", state)
	}
}

func reachState(phone api.Phone) string {
	if step := phone.State().Step; step != "" {
		return step
	}
	return "off"
}
