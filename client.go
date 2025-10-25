package main

import (
	"bufio"
	"fmt"
	"log"
	"net/rpc"
	"os"
	"strings"
)

type Message struct {
	Sender  string
	Content string
}

type Args struct {
	Sender  string
	Message string
}

func main() {
	client, err := rpc.Dial("tcp", "0.0.0.0:42586")
	if err != nil {
		log.Fatal("❌ Connection error:", err)
	}
	defer client.Close()

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Println("💬 Type your message below (type 'exit' to quit):")

	for {
		fmt.Print("> ")
		msg, _ := reader.ReadString('\n')
		msg = strings.TrimSpace(msg)

		if msg == "exit" {
			fmt.Println("👋 Exiting chat...")
			break
		}

		args := Args{Sender: name, Message: msg}
		var chatHistory []Message

		// Call server method
		err = client.Call("ChatServer.SendMessage", &args, &chatHistory)
		if err != nil {
			fmt.Println("⚠️ Error sending message:", err)
			break
		}

		fmt.Println("\n===== Chat History =====")
		for _, m := range chatHistory {
			fmt.Printf("[%s]: %s\n", m.Sender, m.Content)
		}
		fmt.Println("========================\n")
	}
}
