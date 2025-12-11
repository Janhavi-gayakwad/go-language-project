package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type ChatRequest struct {
	Content string `json:"content"`
}

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type OllamaResponse struct {
	Response string `json:"response"`
}

func chatHandler(w http.ResponseWriter, r *http.Request) {
	// Allow CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var userMsg ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&userMsg); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	ollamaReq := OllamaRequest{
		Model:  "llama3",
		Prompt: userMsg.Content,
		Stream: false,
	}

	body, err := json.Marshal(ollamaReq)
	if err != nil {
		http.Error(w, "Failed to encode", http.StatusInternalServerError)
		return
	}

	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Println("❌ Cannot contact Ollama:", err)
		http.Error(w, "Cannot reach Ollama", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var ollamaResp OllamaResponse
	if err := json.Unmarshal(respBody, &ollamaResp); err != nil {
		log.Println("❌ Failed to parse Ollama:", err)
		http.Error(w, "Error reading Ollama", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"response": ollamaResp.Response,
	})
}

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/", fs)
	http.HandleFunc("/chat", chatHandler)

	fmt.Println("✅ Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
