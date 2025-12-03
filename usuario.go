package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	ponteAddr := getEnv("PONTE_ADDR", "ponte:8080")              // endereço da ponte
	targetURL := getEnv("TARGET_URL", "https://www.example.com") // URL que o usuário quer baixar

	log.Println("[USUÁRIO] Conectando na ponte em", ponteAddr)

	// abre conexão com a ponte
	conn, err := net.Dial("tcp", ponteAddr)
	if err != nil {
		log.Fatal("[USUÁRIO] erro ao conectar na ponte:", err)
	}
	defer conn.Close()

	// envia URL, obs: com quebra de linha
	fmt.Fprintln(conn, targetURL)
	log.Println("[USUÁRIO] URL enviada:", targetURL)

	// leitura do HTML retornado pelo servidor via ponte
	body, err := io.ReadAll(conn)
	if err != nil {
		log.Fatal("[USUÁRIO] erro ao ler resposta:", err)
	}

	// salva em arquivo local
	fileName := "pagina.html"
	f, err := os.Create(fileName)
	if err != nil {
		log.Fatal("[USUÁRIO] erro ao criar arquivo HTML:", err)
	}
	defer f.Close()

	n, err := f.Write(body)
	if err != nil {
		log.Fatal("[USUÁRIO] erro ao escrever no arquivo HTML:", err)
	}

	log.Printf("[USUÁRIO] Resposta recebida (%d bytes) e salva em %s\n", n, fileName)
}
