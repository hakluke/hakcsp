package main

import (
	"bufio"
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

const (
	defaultTimeoutSeconds = 10
	maxBodyBytes          = 2 << 20 // 2 MiB
)

func main() {
	concurrencyPtr := flag.Int("t", 8, "Number of threads to utilise. Default is 8.")
	timeoutPtr := flag.Int("timeout", defaultTimeoutSeconds, "Timeout in seconds for each HTTP request. Default is 10.")
	flag.Parse()

	client := newHTTPClient(*timeoutPtr)

	work := make(chan string)
	go func() {
		s := bufio.NewScanner(os.Stdin)
		for s.Scan() {
			work <- s.Text()
		}
		close(work)
	}()

	wg := &sync.WaitGroup{}

	for i := 0; i < *concurrencyPtr; i++ {
		wg.Add(1)
		go doWork(client, work, wg)
	}
	wg.Wait()
}

func newHTTPClient(timeoutSeconds int) *http.Client {
	if timeoutSeconds <= 0 {
		timeoutSeconds = defaultTimeoutSeconds
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	return &http.Client{
		Timeout:   time.Duration(timeoutSeconds) * time.Second,
		Transport: transport,
	}
}

func doWork(client *http.Client, work chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	for rawURL := range work {
		domains, err := fetchDomains(client, rawURL)
		for _, domain := range domains {
			fmt.Println(domain)
		}
		if err != nil {
			log.Println("Error fetching url:", err)
		}
	}
}

func fetchDomains(client *http.Client, rawURL string) ([]string, error) {
	resp, err := client.Get(rawURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	domains := domainsFromHeaders(resp.Header)

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return domains, err
	}
	domains = append(domains, domainsFromHTML(string(body))...)
	return domains, nil
}
