package main

import (
	"bufio"
	"fmt"
	"net/rpc"
	"os"
	"strings"
)

type JoinResponse struct {
	ID int
}

type Message struct {
	From    int
	Content string
}

func main() {
	client, err := rpc.Dial("tcp", "localhost:1234")
	if err != nil {
		fmt.Println("Error connecting:", err)
		return
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	// Join the chat
	var joinRes JoinResponse
	err = client.Call("ChatServer.Join", name, &joinRes)
	if err != nil {
		fmt.Println("Join error:", err)
		return
	}

	fmt.Printf("You joined the chat! Your ID = %d\n", joinRes.ID)

	// --- receiving goroutine ---
	go func() {
		for {
			var msg string
			err := client.Call("ChatServer.Receive", joinRes.ID, &msg)
			if err == nil && msg != "" {
				fmt.Println("\n" + msg)
			}
		}
	}()

	// --- sending loop ---
	for {
		fmt.Print("Enter message (or 'exit'): ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		if text == "exit" {
			fmt.Println("Goodbye!")
			return
		}

		sendMsg := Message{
			From:    joinRes.ID,
			Content: text,
		}

		err = client.Call("ChatServer.SendMessage", sendMsg, nil)
		if err != nil {
			fmt.Println("Send error:", err)
		}
	}
}
