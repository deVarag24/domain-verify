package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	// enter your email
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Printf("Enter your email domain: ")
	for scanner.Scan() {
		emailDomain := scanner.Text()
		checkDomain(emailDomain)
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Error: %v\n", err)
	}
}

func checkDomain(emailDomain string) {
	var hasMX, hasSPF, hasDMARC bool
	var spfRecord, dmarcRecord string

	mxRecords, err := net.LookupMX(emailDomain)
	if err != nil {
		log.Printf("Error looking up MX records for %s: %v\n", emailDomain, err)
	} else if len(mxRecords) > 0 {
		hasMX = true
	}

	txtRecords, err := net.LookupTXT(emailDomain)
	if err != nil {
		log.Printf("Error looking up TXT records for %s: %v\n", emailDomain, err)
	} else {
		for _, record := range txtRecords {
			if strings.HasPrefix(record, "v=spf1") {
				hasSPF = true
				spfRecord = record
				break
			}
		}
	}

	dmarcRecords, err := net.LookupTXT("_dmarc." + emailDomain)
	if err != nil {
		log.Printf("Error looking up DMARC record for %s: %v\n", emailDomain, err)
	} else {
		for _, record := range dmarcRecords {
			if strings.HasPrefix(record, "v=DMARC1") {
				hasDMARC = true
				dmarcRecord = record
				break
			}
		}
	}
	fmt.Println("Domain, hasMX, hasSPF, spfRecord, hasDMARC, dmarcRecord")
	fmt.Printf("%s, %t, %t, %s, %t, %s\n", emailDomain, hasMX, hasSPF, spfRecord, hasDMARC, dmarcRecord)
}
