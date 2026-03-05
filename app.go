package main

import (
	"flag"
	"fmt"
	"os"
	"scann/network"
	"scann/ports"
)

func main() {

	// Flags
	target := flag.String("t", "0", "Target")
	scanNetwork := flag.Bool("sn", false, "Network scanner mode")
	threads := flag.Int("th", 100, "Threads for scanning")
	timeoutConnection := flag.Uint("tc", 250, "Timeout of per 1 connection")
	verbose := flag.Bool("v", false, "Verbose scanning result")

	// Port scanner flags
	maximal := flag.Int("mxp", 5016, "Maximal port to scan")
	minimal := flag.Int("mnp", 0, "Minimal port to scan")

	// Network flags
	lastOtcetEnd := flag.Int("lo", 255, "Otcet of last address for scan")

	flag.Parse()

	if *scanNetwork {
		if *lastOtcetEnd > 255 {
			fmt.Println("Last otcet must be less than 256. Use ./scan -sn 192.168.1.0 255")
			os.Exit(1)
		}

		hosts := network.SetUpHosts(*target, *lastOtcetEnd)
		if hosts == nil {
			fmt.Println("Invalid address. Caution: use only IPv4")
			os.Exit(1)
		}

		results := network.ScanNetwork(hosts, *threads, *timeoutConnection)

		fmt.Printf("Network report for %s-%d:\n  ADDRESS\t\tSTATE\n", *target, *lastOtcetEnd)

		for _, result := range results {
			switch *verbose {
			case true:
				{
					if result.State == true {
						fmt.Printf("  %s\t\treachble\n", result.Host)
					} else {
						fmt.Printf("  %s\t\tunreachble\n", result.Host)
					}
				}
			case false:
				{
					if result.State {
						fmt.Printf("  %s\t\treachble\n", result.Host)
					}
				}
			}
		}

		os.Exit(0)
	} else {
		if *minimal > *maximal {
			fmt.Println("Minimal port cannot be bigger than maximal")
			os.Exit(1)
		}

		portsForScan := make([]int, 0)
		for i := *minimal; i <= *maximal; i++ {
			portsForScan = append(portsForScan, i)
		}

		results, err := ports.Scan(portsForScan, *target, *threads, *timeoutConnection)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Printf("Port scan report for %s [%d:%d]\n  PORT\t\tSTATUS\t\tSERVICE\n", *target, *minimal, *maximal)
		for _, result := range results {
			switch *verbose {
			case true:
				{
					if result.State {
						fmt.Printf("  %d\t\topen\t\t%s\n", result.Port, result.Banner)
					} else {
						fmt.Printf("  %d\t\tclose\t\t%s\n", result.Port, result.Banner)
					}
				}
			case false:
				{
					if result.State {
						fmt.Printf("  %d\t\topen\t\t%s\n", result.Port, result.Banner)
					}
				}
			}
		}

		os.Exit(0)
	}
}
