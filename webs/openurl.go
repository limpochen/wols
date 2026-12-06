package webs

import (
	"strconv"

	"wols/config"
)

// OpenBrowser opens the local WEB service page with the user's default browser.
//
// Call it only after the listener is ready, otherwise the page may still
// refuse the connection.
func OpenBrowser() error {
	url := "http://127.0.0.1:" + strconv.Itoa(config.Cfg.Webs.WebsPort) + "/"
	return openURL(url)
}
