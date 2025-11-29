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

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("domain, hasMx, hasSPF,spfRecord, hasDMARC, dmarcRecord")
	read, err := reader.ReadString('\n')

	if err != nil {
		log.Fatalf("Error reading e-mail: %v\n", err)
	}
	domain := strings.TrimSpace(read)

	checkDomain(domain)

}

func checkDomain(domain string) {
	var hasMx, hasSPF, hasDMARC bool
	var spfRecord, dmarcRecord string

	mxRecords, err := net.LookupMX(domain)
	if err != nil {
		log.Fatalf("Error: %v\n", err)
	}
	if len(mxRecords) > 0 {
		hasMx = true
	}
	records, err := net.LookupTXT(domain)
	if err != nil {
		log.Fatalf("Error:%v", err)
	}

	for _, record := range records {
		if strings.HasPrefix(record, "v=spf1") {
			hasSPF = true
			spfRecord = record
			break
		}
	}

	dmarcRecords, err := net.LookupTXT("_dmarc." + domain)
	if err != nil {
		log.Fatalf("Error:%v", err)
	}
	for _, record := range dmarcRecords {
		if strings.HasPrefix(record, "v=DMARC1") {
			hasDMARC = true
			dmarcRecord = record
			break
		}
	}

	fmt.Printf("%v, %v, %v, %v, %v, %v", domain, hasMx, hasSPF, spfRecord, hasDMARC, dmarcRecord)

}
