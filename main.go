package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type ResponseProfile struct {
	Label        string
	StatusCode  int
	BodyLength  int
	Snippet     string
}

func main() {
	printBannerajah()

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter login URL: ")
	target, _ := reader.ReadString('\n')
	target = strings.TrimSpace(target)

	analyzeAuthBehavior(target)
}

func analyzeAuthBehavior(targetURL string) {
	client := createHTTPClient()

	testCases := []struct {
		label    string
		username string
		password string
	}{
		{"EMPTY_CREDENTIALS", "", ""},
		{"INVALID_USERNAME", "randomuser123", "password"},
		{"INVALID_PASSWORD", "admin", "wrongpassword"},
	}

	var results []ResponseProfile

	for _, tc := range testCases {
		resp := sendLoginRequest(client, targetURL, tc.username, tc.password)
		results = append(results, resp)
	}

	compareResponses(results)
}

func createHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // observation only
			},
		},
	}
}

func sendLoginRequest(client *http.Client, targetURL, username, password string) ResponseProfile {
	data := url.Values{}
	data.Set("username", username)
	data.Set("password", password)

	resp, err := client.PostForm(targetURL, data)
	if err != nil {
		return ResponseProfile{
			Label:       "ERROR",
			StatusCode: 0,
			BodyLength: 0,
			Snippet:    err.Error(),
		}
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	snippet := extractSnippet(string(body))

	return ResponseProfile{
		Label:       fmt.Sprintf("user='%s'", username),
		StatusCode: resp.StatusCode,
		BodyLength: len(body),
		Snippet:    snippet,
	}
}

func extractSnippet(body string) string {
	body = strings.ToLower(body)
	if len(body) > 120 {
		return body[:120]
	}
	return body
}

func compareResponses(results []ResponseProfile) {
	fmt.Println("\n=== Analysis Result ===")

	base := results[0]

	for _, r := range results[1:] {
		if r.StatusCode != base.StatusCode {
			fmt.Println("[MEDIUM] Inconsistent status codes detected")
		}

		diff := abs(r.BodyLength - base.BodyLength)
		if diff > 100 {
			fmt.Println("[MEDIUM] Significant response length difference detected")
		}

		if r.Snippet != base.Snippet {
			fmt.Println("[INFO] Response message variation detected")
		}
	}

	fmt.Println("\n--- Raw Profiles ---")
	for _, r := range results {
		fmt.Printf(
			"%s | Status: %d | Length: %d\n",
			r.Label, r.StatusCode, r.BodyLength,
		)
	}

	fmt.Println("\nConclusion:")
	fmt.Println("Potential authentication logic inconsistencies detected.")
	fmt.Println("Manual review recommended.")
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func printBannerajah() {
	fmt.Println(`                                                   
  ▄▄▄                                              
 █▀██  ██  ██▀▀                                    
   ██  ██  ██       ▄▄                             
   ██  ██  ██ ▄▀▀█▄ ██ ▄█▀▀█▄ █▄ ██▀▄▀▀█▄▀█▄ █▄ ██▀
   ██▄ ██▄ ██ ▄█▀██ ████   ██▄██▄██ ▄█▀██ ██▄██▄██ 
   ▀████▀███▀▄▀█▄██▄██ ▀█▄  ▀██▀██▀▄▀█▄██  ▀██▀██▀ 
                                                                                               
Web Authentication Behaviour Analyzer by dhy
`)
}
