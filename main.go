package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"
)

type Counts struct {
	Plugins int `json:"plugins"`
	Themes  int `json:"themes"`
	Core    int `json:"wordpress"`
	Total   int `json:"total"`
}

type CoreUpdate struct {
	Response       string `json:"response"`
	Download       string `json:"-"`
	Locale         string `json:"locale"`
	Packages       string `json:"-"`
	CurrentVersion string `json:"-"`
	Version        string `json:"version"`
	MinPHP         string `json:"php_version"`
	Mysql          string `json:"-"`
	Bundled        string `json:"-"`
	Partial        string `json:"-"`
	Current        string `json:"current_version"`
}

type PHPMap[T any] map[string]T

type PluginsUpdate struct {
	ID              string         `json:"id,omitempty"`
	Plugin          string         `json:"plugin"`
	NewVersion      string         `json:"new_version"`
	URL             string         `json:"-"`
	Package         string         `json:"-"`
	Icons           PHPMap[string] `json:"-"`
	Banners         PHPMap[string] `json:"-"`
	BannersRTL      PHPMap[string] `json:"-"`
	Requires        string         `json:"requires"`
	Tested          string         `json:"tested"`
	RequiresPhp     string         `json:"requires_php,omitempty"`
	RequiresPlugins []string       `json:"requires_plugins,omitempty"`
	ReleaseDate     string         `json:"-"`
	LicenseValid    *bool          `json:"license_valid,omitempty"`
	CurrentVersion  string         `json:"current_version,omitempty"`
}

type ThemeUpdate struct {
	Theme          string `json:"theme"`
	NewVersion     string `json:"new_version"`
	URL            string `json:"-"`
	Package        string `json:"-"`
	Requires       string `json:"requires"`
	RequiresPhp    string `json:"requires_php"`
	CurrentVersion string `json:"current_version,omitempty"`
}

type WordPressAPIResponse struct {
	Counts  Counts                `json:"counts"`
	Core    []CoreUpdate          `json:"core"`
	Plugins PHPMap[PluginsUpdate] `json:"plugins"`
	Themes  []ThemeUpdate         `json:"themes"`
}

func getWordPressApiResponse(url, username, secret string) (WordPressAPIResponse, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return WordPressAPIResponse{}, fmt.Errorf("error when creating the request: %w", err)
	}

	req.SetBasicAuth(username, secret)

	req.Header.Set("Accept", "application/json")

	response, err := client.Do(req)
	if err != nil {
		return WordPressAPIResponse{}, fmt.Errorf("error fetching data from WordPress API: %w", err)
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
		}
	}(response.Body)

	responseData, err := io.ReadAll(response.Body)

	if response.StatusCode != 200 {
		err = fmt.Errorf("error fetching data from WordPress API: %s", string(responseData))
	}
	if err != nil {
		return WordPressAPIResponse{}, fmt.Errorf("error reading response body: %w", err)
	}

	var result WordPressAPIResponse
	err = json.Unmarshal(responseData, &result)
	if err != nil {
		return WordPressAPIResponse{}, fmt.Errorf("Error unmarshalling JSON: %w", err)
	}

	return result, nil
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
		return
	}
	fmt.Println("Affichage des données : ")
	fmt.Println(data)
}
