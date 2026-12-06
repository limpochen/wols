package webs

import (
	"net"
	"strconv"

	"wols/config"
)

// OpenBrowser opens the local WEB service page with the user's default browser.
//
// Call it only after the listener is ready, otherwise the page may still
// refuse the connection.
func OpenBrowser() error {
	// A wildcard bind address is not a reachable page address, so fall back
	// to the loopback address in that case.
	host := config.Cfg.Webs.WebsAddr
	if host == "0.0.0.0" || host == "::" || host == "" {
		host = "127.0.0.1"
	}
	url := "http://" + net.JoinHostPort(host, strconv.Itoa(config.Cfg.Webs.WebsPort)) + "/"
	return openURL(url)
}
