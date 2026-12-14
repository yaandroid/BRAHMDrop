// Command brahmrelay is the BRAHM Drop "connect from anywhere" relay server.
// Run it on a VPS; devices register with a code and can then be reached from
// any network by that code.
//
// Brahm InnerBrain Technologies Pvt. Ltd. — Developed by Sandeep Kushwah.
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	"brahmdrop/internal/netutil"
	"brahmdrop/internal/relay"
)

func main() {
	var (
		port     = flag.Int("port", relay.DefaultPort, "relay TCP port")
		httpPort = flag.Int("http", 0, "optional HTTP status port (0 = off)")
		quiet    = flag.Bool("quiet", false, "reduce logging")
	)
	flag.Parse()

	srv := relay.NewServer(!*quiet)

	if *httpPort != 0 {
		go func() {
			http.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprintf(w, "BRAHM Drop relay — %s\n", srv.Stats())
			})
			_ = http.ListenAndServe(fmt.Sprintf(":%d", *httpPort), nil)
		}()
	}

	addr := fmt.Sprintf(":%d", *port)
	fmt.Println("========================================================")
	fmt.Println("  BRAHM Drop Relay")
	fmt.Println("  Brahm InnerBrain Technologies Pvt. Ltd.")
	fmt.Println("  Developed by Sandeep Kushwah")
	fmt.Println("========================================================")
	fmt.Printf("  Listening on TCP %s\n", addr)
	fmt.Println("--------------------------------------------------------")
	fmt.Println("  In the BRAHM Drop app -> Remote -> Relay server, type")
	fmt.Println("  ONE of these addresses:")
	fmt.Printf("    same PC .......  127.0.0.1:%d\n", *port)
	for _, ip := range netutil.LocalIPs() {
		fmt.Printf("    same Wi-Fi ....  %s:%d\n", ip, *port)
	}
	fmt.Println("  (for the internet, use this server's public IP and")
	fmt.Printf("   open/forward TCP port %d)\n", *port)
	fmt.Println("========================================================")

	if err := srv.ListenAndServe(addr); err != nil {
		fmt.Fprintln(os.Stderr, "relay error:", err)
		os.Exit(1)
	}
}
