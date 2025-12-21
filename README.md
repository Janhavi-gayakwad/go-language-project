# go-language-project
# **Smart AI Chatbot**
A modern AI-powered chatbot web application built using HTML, CSS, JavaScript, and Go (Golang), integrated with Ollama (LLaMA 3) for intelligent responses.
The project features a clean UI, real-time chat interaction, and a typing indicator for better user experience.

# Features
 Interactive chat interface
 Real-time AI responses using LLaMA 3 (Ollama)
 Typing indicator animation
 Clean and modern UI design
 REST API backend built with Golang
 Lightweight and easy to run locally

# Tech Stack
 1.Frontend
HTML5
CSS3
JavaScript (Fetch API)

 2.Backend
Go (Golang)
Net/HTTP package
Ollama API (LLaMA 3 model)

# Project Structure
smart-ai-chatbot/
│
├── main.go              # Go backend server
├── go.mod               # Go module file
│
├── static/
│   ├── index.html       # Chatbot UI
│   ├── style.css        # Styling
│   └── script.js        # Frontend logic
│
└── README.md

# Prerequisites
Go (v1.20 or later)
Ollama installed locally
LLaMA 3 model pulled in Ollama
ollama pull llama3

# How to Run the Project
1️. Clone the repository
git clone(https://github.com/Janhavi-gayakwad/go-language-project/tree/main/chatbot)
cd smart-ai-chatbot

2️. Start Ollama
Make sure Ollama is running on:
http://localhost:11434

3️. Run the Go server
go run main.go

4️. Open in Browser
http://localhost:8080

# API Flow
User sends a message from the UI
Frontend sends a POST request to /chat
Go backend forwards the prompt to Ollama
Ollama (LLaMA 3) generates a response
Response is displayed in the chat UI

# UI Preview
Clean chat layout with user and bot messages, animated typing indicator, and responsive design.

# Screenshots
https://github.com/Janhavi-gayakwad/go-language-project/tree/main/chatbot/screenshot


