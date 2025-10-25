#  Go RPC Chatroom

##  Description
This is a simple **chatroom application** built using **Go RPC**.  
Each client can connect to the server, send messages, and receive the full chat history from all users.

🎥 Demo Video

🔗[https://drive.google.com/file/d/1DnoSWgh3Ghl8zVcCUkEJDYHPQudi9hEU/view?usp=sharing]


### 1️ Run the Server
```bash
go run server.go

### 1️ Run the client
```bash
go run client.go

## Features

Multiple clients can connect at once.

Every message is stored on the server.

Each new message returns the full conversation history.

Type exit to leave the chat.