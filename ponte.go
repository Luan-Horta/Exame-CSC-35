package main

import (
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
	listenAddr := getEnv("LISTEN_ADDR", ":8080")         // porta onde o usuário se conecta
	serverAddr := getEnv("SERVER_ADDR", "servidor:9000") // endereço do servidor real

	// inicia listener da ponte
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatal("erro ao escutar na ponte:", err)
	}
	log.Println("[PONTE] Escutando em", listenAddr, "→ encaminhando para", serverAddr)

	for {
		clientConn, err := ln.Accept() // aceita conexão do usuário
		if err != nil {
			log.Println("[PONTE] erro no accept:", err)
			continue
		}
		go handleConn(clientConn, serverAddr) // cada conexão em goroutine
	}
}

/* handleConn() recebe a conexão do usuário e endereço do servidor para criar um túnel TCP entre usuário e servidor.
Encaminha dados nos dois sentidos (usuário->servidor e servidor->usuário). */

func handleConn(clientConn net.Conn, serverAddr string) {
	log.Println("[PONTE] Nova conexão do usuário:", clientConn.RemoteAddr())
	defer clientConn.Close()

	// abre conexão com o servidor
	serverConn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		log.Println("[PONTE] erro conectando no servidor:", err)
		return
	}
	defer serverConn.Close()

	done := make(chan struct{}, 2)

	// dados do usuário para servidor
	go func() {
		io.Copy(serverConn, clientConn)
		done <- struct{}{}
	}()

	// dados do servidor para usuário
	go func() {
		io.Copy(clientConn, serverConn)
		done <- struct{}{}
	}()

	<-done
	log.Println("[PONTE] Encerrando túnel usuário-servidor")
}
