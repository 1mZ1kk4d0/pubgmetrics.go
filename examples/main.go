package main

import (
	"context"
	"log"
	"zikka/pmgo"
)

func main() {
	client := pmgo.NewClient()

	client.OnIgnChange(func(p pmgo.Player) {
		log.Println("Nick trocado:", p.Nicknames.Lasted)
	})

	client.OnPlayerBanned(func(p pmgo.Player) {
		log.Println("Player banido:", p.AccountID)
	})

	err := client.Connect(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	select {}
}
