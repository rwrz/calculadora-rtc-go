// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Subir põe o contêiner oficial no ar (--cpus 4) e espera a rota de versão responder.
func Subir(imagem, nome string, porta int) error {
	exec.Command("docker", "rm", "-f", nome).Run()
	out, err := exec.Command("docker", "run", "-d", "--name", nome, "--cpus", "4", "-p",
		fmt.Sprintf("127.0.0.1:%d:8080", porta), imagem).CombinedOutput()
	if err != nil {
		return fmt.Errorf("docker run: %v: %s", err, out)
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/api/calculadora/dados-abertos/versao", porta)
	for i := 0; i < 90; i++ {
		if r, err := http.Get(url); err == nil {
			r.Body.Close()
			if r.StatusCode == 200 {
				return nil
			}
		}
		time.Sleep(time.Second)
	}
	return fmt.Errorf("o contêiner %s não respondeu em 90 s", nome)
}

// CopiarBase tira o .db de dentro da imagem sem subir a aplicação (docker create + docker cp).
func CopiarBase(imagem, destino string) error {
	id, err := exec.Command("docker", "create", imagem).Output()
	if err != nil {
		return fmt.Errorf("docker create: %w", err)
	}
	cid := strings.TrimSpace(string(id))
	defer exec.Command("docker", "rm", cid).Run()
	if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
		return err
	}
	if out, err := exec.Command("docker", "cp", cid+":/app/calculadora/db/calculadora-pro.db", destino).CombinedOutput(); err != nil {
		return fmt.Errorf("docker cp: %v: %s", err, out)
	}
	return nil
}
