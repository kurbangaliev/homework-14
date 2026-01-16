package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"testing"
	"time"
)

type HelloData struct {
	Message string `json:"message"`
}

func TestCities(t *testing.T) {
	fmt.Println("Testing http server")

	fmt.Println("Starting http server")
	startingWaitServer()

	fmt.Println("Check request and response")

	resp, err := http.Get("http://localhost:8080/hello")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(body))
	if resp.StatusCode != 200 {
		t.Errorf(`Status Code = %d, %d, want match for %#q`, resp.StatusCode, 200, resp.StatusCode)
	} else {
		fmt.Printf("StatusCode check success. %d\n", resp.StatusCode)
	}

	if resp.Status != "200 OK" {
		t.Errorf(`Status = %s, %s, want match for %#q`, resp.Status, "200 OK", resp.StatusCode)
	} else {
		fmt.Printf("StatusCode check success. %s\n", resp.Status)
	}

	var header = resp.Header.Get("Content-Type")
	if header != "application/json" {
		t.Errorf(`Content-Type = %s, %s, want match for %#q`, header, "application/json", header)
	} else {
		fmt.Printf("Content-Type check success. %s\n", header)
	}

	var bodyHello HelloData
	err = json.NewDecoder(bytes.NewBuffer(body)).Decode(&bodyHello)
	if err != nil {
		log.Println(err)
	}

	checkStr := `{"message":"hello, world!"}`
	checkStrBytes := []byte(checkStr)
	var checkHello HelloData
	err = json.Unmarshal(checkStrBytes, &checkHello)
	if err != nil {
		log.Println(err)
	}

	if bodyHello != checkHello {
		t.Errorf(`Body = %s, want match for %#q`, checkHello, bodyHello)
	} else {
		fmt.Printf("Body check success. %s = %s\n", bodyHello, checkHello)
	}

	log.Printf("serving for 1 seconds")
	time.Sleep(1 * time.Second)

	shutdownServer()

}
