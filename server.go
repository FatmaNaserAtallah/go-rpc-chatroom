package main

import (
	"fmt"
	"log"
	"net"
	"net/rpc"
	"sync"
)

// Message structure
type Message struct {
	Sender  string
	Content string
}

// RPC struct
type ChatServer struct {
	messages []Message
	mu       sync.Mutex
}

// Args struct for RPC call
type Args struct {
	Sender  string
	Message string
}

// SendMessage: store message & return full chat history
func (c *ChatServer) SendMessage(args *Args, reply *[]Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// store new message
	c.messages = append(c.messages, Message{Sender: args.Sender, Content: args.Message})

	// return all messages
	*reply = c.messages
	fmt.Printf("[%s]: %s\n", args.Sender, args.Message)
	return nil
}

func main() {
	server := new(ChatServer)
	rpc.Register(server)

	address, err := net.ResolveTCPAddr("tcp", "0.0.0.0:42586")
	if err != nil {
		log.Fatal("Error resolving address:", err)
	}

	listener, err := net.ListenTCP("tcp", address)
	if err != nil {
		log.Fatal("Error listening:", err)
	}

	fmt.Println("💬 Chat Server is running on port 42586 ...")
	rpc.Accept(listener)
}
