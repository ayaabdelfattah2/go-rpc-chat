# Assignment 05 -- Real-Time RPC Chat System (Go)

This project is an implementation of a real-time chat system using **Go
RPC**,\
**goroutines**, **channels**, and **mutex locking**.

It expands the previous RPC chat assignment by supporting **real-time
broadcasting** instead of returning full message history.

------------------------------------------------------------------------

## 🚀 Features

### ✔ Real-Time Broadcasting

-   When a client joins, the server broadcasts:\
    **"User \[ID\] joined the chat!"**
-   When a client sends a message, it is broadcast to all other clients.
-   The sender does **NOT** receive their own message (no self-echo).

### ✔ Concurrency with Go Routines

-   Each client has:
    -   A goroutine to **receive** messages
    -   A goroutine (main loop) to **send** messages

### ✔ Channels for Client Communication

-   Each client gets a **private channel** from the server.
-   All broadcast messages are pushed into these channels.

### ✔ Safe Shared State

-   Server uses a **Mutex** to protect the shared `clients` map.

------------------------------------------------------------------------

## 📁 Project Structure

    /chat-system/
        server.go
        client.go
        README.md

------------------------------------------------------------------------

## 🖥 How the System Works

### 1️⃣ **Client Joins**

Client sends its name → server assigns unique ID → server creates
private channel.

### 2️⃣ **Receiving Messages**

Client runs a goroutine that continuously calls:

    ChatServer.Receive

This blocks until a new broadcast message arrives.

### 3️⃣ **Sending Messages**

Client sends message with:

    ChatServer.SendMessage

### 4️⃣ **Broadcasting**

Server sends any message to all connected clients using goroutines.

------------------------------------------------------------------------

## ▶️ Running the Project

### Start the server:

``` sh
go run server.go
```

### Run one or more clients:

``` sh
go run client.go
```

Each client will: - Enter a username - Get an ID from the server -
Receive live updates - Send messages in real time

------------------------------------------------------------------------

## 📌 Requirements Met (per assignment instructions)

-   [x] RPC must support multiple clients and servers
-   [x] Real-time broadcasting
-   [x] Message from any client goes to all others
-   [x] No self-echo
-   [x] Used goroutines + channels
-   [x] Used Mutex to sync shared client list
-   [x] Clean and modular Go code
-   [x] Uploaded in a **new GitHub repo** (not the old one)

------------------------------------------------------------------------

## 📝 Notes

This project is designed according to the assignment specifications and
demonstrates real-time communication using Go concurrency patterns.

------------------------------------------------------------------------

## 👤 Author
**Aya Abdelfattah**  
Faculty of Engineering — Tanta University