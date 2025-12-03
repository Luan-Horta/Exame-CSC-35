package main

import (
	"log"
	"os"
	"os/exec"
)

func main() {
	// Executa o docker compose para subir servidor, ponte e usuário
	cmd := exec.Command("docker", "compose", "up", "--build", "servidor", "ponte", "usuario")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Println("Subindo containers: servidor, ponte e usuario...")
	if err := cmd.Run(); err != nil {
		log.Fatalf("erro ao executar docker compose: %v", err)
	}
}
