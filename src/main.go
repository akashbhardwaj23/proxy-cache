package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"

	"github.com/akashbhardwaj23/proxy/proxy-caching/server/proxy"
)

func main() {
	portPtr := flag.Int("port", 0, "Port for the website")
	originPtr := flag.String("origin", "", "Website Location")

	//PARSES FLAG FROM TERMINAL INPUTS
	flag.Parse()

	if *portPtr == 0 || *originPtr == "" {
		fmt.Fprintln(os.Stderr, "Error: The -port and -origin flag is required.")
		flag.Usage() // Print help instructions automatically
		os.Exit(1)
	}

	if *portPtr <= 0 && *portPtr > 65535 {
		fmt.Fprintln(os.Stderr, "Error: The -port Range is out of bounds")
		flag.Usage() // Print help instructions automatically
		os.Exit(1)
	}

	v := isValidURL(originPtr)

	if !v {
		fmt.Fprintln(os.Stderr, "Error: The -origin is invalid")
		flag.Usage() // Print help instructions automatically
		os.Exit(1)
	}

	proxy := proxy.NewProxy(originPtr)

	http.HandleFunc("/", proxy.HandleHttp)

	port := strconv.Itoa(*portPtr)
	fmt.Printf("Starting the Server on Port %s\n", strconv.Itoa(*portPtr))
	fmt.Printf("Forwarding request to %s\n", *originPtr)

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("Server failed to start: ", err)
	}

}

func isValidURL(urlToCheck *string) bool {
	u, err := url.ParseRequestURI(*urlToCheck)
	if err != nil {
		return false // Failed basic parsing rules
	}

	// Ensure it has a web protocol scheme and a host destination
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	if u.Host == "" {
		return false
	}

	return true
}
