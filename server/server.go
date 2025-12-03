package main

import (
	"errors"
	"fmt"
	"net"
	"net/rpc"
	"sync"
)

// ============= Data Types =============
type ChatServer struct {
	mu      sync.Mutex
	clients map[int]chan string
	nextID  int
}

type JoinResponse struct {
	ID int
}

type Message struct {
	From    int
	Content string
}

// ============= Server Methods =============

// Join: add new client and create a channel for them
func (s *ChatServer) Join(name string, res *JoinResponse) error {
	s.mu.Lock()
	id := s.nextID
	s.nextID++
	ch := make(chan string, 10) // buffered channel
	s.clients[id] = ch
	s.mu.Unlock()

	// Broadcast that a new user joined
	s.broadcast(fmt.Sprintf("User %d (%s) joined the chat!", id, name), -1)

	res.ID = id
	return nil
}

// SendMessage: broadcast message to all except sender
func (s *ChatServer) SendMessage(msg Message, _ *struct{}) error {
	s.broadcast(fmt.Sprintf("User %d: %s", msg.From, msg.Content), msg.From)
	return nil
}

// Receive: pop one message from client's channel
func (s *ChatServer) Receive(id int, reply *string) error {
	s.mu.Lock()
	ch, ok := s.clients[id]
	s.mu.Unlock()

	if !ok {
		return errors.New("client not found")
	}

	*reply = <-ch // wait for message
	return nil
}

// ============= Helper =============

func (s *ChatServer) broadcast(msg string, except int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for id, ch := range s.clients {
		if id == except {
			continue // no self-echo
		}
		// send the message in a goroutine (non-blocking)
		go func(c chan string) {
			c <- msg
		}(ch)
	}
}

// ============= Main =============

func main() {
	server := &ChatServer{
		clients: make(map[int]chan string),
		nextID:  1,
	}

	rpc.Register(server)

	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		fmt.Println("Server start error:", err)
		return
	}

	fmt.Println("Chat server running on port 1234")
	for {
		conn, _ := listener.Accept()
		go rpc.ServeConn(conn)
	}
}
