package main

import (
	"flag"
	"fmt"
	"net"
	"time"
)

func main() {
	//THe Commands in the CLI
	host := flag.String("host", "scanme.nmap.org", "Host/IP to scan")
	portToSCANfrom := flag.Int("start", 20, "Start port")
	lastPortTOScan := flag.Int("end", 80, "End port")

	flag.Parse()

	fmt.Printf("Scanning %s (ports %d to %d)...\n", *host, *portToSCANfrom, *lastPortTOScan)

	for port := *portToSCANfrom; port <= *lastPortTOScan; port++ {
		address := net.JoinHostPort(*host, fmt.Sprintf("%d", port))

		conn, err := net.DialTimeout("tcp", address, 1*time.Second)

		if err != nil {
			continue
		}

		conn.Close()
		fmt.Printf("[+] Port %d is OPEN\n", port)
	}

	fmt.Println("Scan complete.")
}
