package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	fmt.Println("=== Hackerocked Go Network Tool ===")
	url := "https://httpbin.org/get"
	
	client := http.Client{
		Timeout: 2 * time.Second,
	}
	
	resp, err := client.Get(url)
	if err != nil {
		fmt.Println("[-] Connection error:", err)
		return
	}
	defer resp.Body.Close()
	
	fmt.Println("[+] Target URL:", url)
	fmt.Println("[+] Server Status:", resp.Status)
}
