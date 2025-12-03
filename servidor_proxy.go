package main

import (
	"bufio"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
)

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	listenAddr := getEnv("LISTEN_ADDR", ":9000") // porta que a ponte usa para acessar o servidor

	ln, err := net.Listen("tcp", listenAddr) // TCP simples
	if err != nil {
		log.Fatal("erro ao escutar no servidor:", err)
	}
	log.Println("[SERVIDOR] Escutando em", listenAddr)

	for {
		conn, err := ln.Accept() // recebe requisição encaminhada pela ponte
		if err != nil {
			log.Println("[SERVIDOR] erro no accept:", err)
			continue
		}
		go handleConn(conn)
	}
}

/* handleConn() recebe a conexão vinda da ponte.
faz uma requisição HTTP para a internet e devolve o conteúdo da resposta diretamente pela mesma conexão.
atua como o servidor proxy que busca a página solicitada. */

func handleConn(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	// primeira linha recebida deve ser a URL
	line, err := reader.ReadString('\n')
	if err != nil {
		log.Println("[SERVIDOR] erro lendo URL:", err)
		return
	}

	url := strings.TrimSpace(line)
	if url == "" {
		log.Println("[SERVIDOR] URL vazia recebida")
		return
	}

	log.Println("[SERVIDOR] Recebida URL:", url)

	// requisição para internet
	resp, err := http.Get(url)
	if err != nil {
		log.Println("[SERVIDOR] erro no http.Get:", err)
		return
	}
	defer resp.Body.Close()

	// envia o corpo da resposta para ponte
	n, err := io.Copy(conn, resp.Body)
	if err != nil {
		log.Println("[SERVIDOR] erro copiando corpo da resposta:", err)
		return
	}

	log.Printf("[SERVIDOR] Resposta enviada (%d bytes)\n", n)
}
