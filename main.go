package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"
)

func getWordPressApiResponse(url, username, secret string) ([]byte, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("error when creating the request: %w", err)
	}

	req.SetBasicAuth(username, secret)

	req.Header.Set("Accept", "application/json")

	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error fetching data from WordPress API: %w", err)
	}

	defer response.Body.Close()

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	return responseData, nil
}

func prompt(r *bufio.Reader, label string) string {
	fmt.Println(label)
	line, _ := r.ReadString('\n')
	return strings.TrimSpace(line)
}

func promptSecret(label string) string {
	fmt.Println(label)
	b, _ := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()

	return strings.TrimSpace(string(b))
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	url := prompt(reader, "Entez l'url du site")
	username := prompt(reader, "Entrez le nom d'utilisateur de votre compte utilisateur WordPress")
	secret := promptSecret("Entrez le mot de passe d'application de votre compte utilisateur WordPress")

	data, err := getWordPressApiResponse(url, username, secret)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des données de l'API WordPress:", err)
	}

	fmt.Println(string(data))
}
