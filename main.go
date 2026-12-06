//go:generate go-winres make --arch amd64
package main

import (
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"wols/config"
	"wols/llog"
	"wols/nic"
	"wols/recent"
	"wols/webs"
	"wols/wol"
)

func main() {
	err := config.Usage()
	if err != nil {
		fmt.Println(err)
		return
	}

	if err = config.Cfg.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		return
	}

	if config.HWAddr != "" {
		hwAddr, err := nic.StringToMAC(config.HWAddr)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		wol.BroadcastMagicPack(hwAddr, "Command line")
		return
	}

	if !config.Cfg.Wols.EnableWols && !config.Cfg.Webs.EnableWebs {
		fmt.Fprintln(os.Stderr, "No services are enabled, Modify the configuration file to enable it.")
		return
	}

	llog.InitLlog(config.Cfg.Llog)

	if err = config.Cfg.Llog.LevelLog(llog.LvlInfo, "WOLS started."); err != nil {
		fmt.Println("Log to file:", err)
		return
	}

	err = recent.Load()
	if err != nil {
		llog.Debug(err.Error())
	}

	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	chWols := make(chan string)
	chWebs := make(chan string)

	if config.Cfg.Wols.EnableWols {
		go wol.WOLServ(chWols)
	}

	if config.Cfg.Webs.EnableWebs {
		go webs.WEBServ(chWebs)
	}

	for {
		interrupt := false
		select {
		case status := <-chWols:
			if status == "ok" {
				llog.Info("WOL Server listen on port:" + strconv.Itoa(config.Cfg.Wols.WolsPort))
			}
			if status == "error" {
				llog.Error("interrupt by Wols: " + status)
				interrupt = true
			}
		case status := <-chWebs:
			if status == "ok" {
				llog.Info("WEB Server listen on port:" + strconv.Itoa(config.Cfg.Webs.WebsPort))
				// The server is listening only now, so the page is guaranteed to
				// be reachable when the browser is opened.
				if !config.NoBrowser {
					if err := webs.OpenBrowser(); err != nil {
						llog.Warn("Failed to open browser: " + err.Error())
					}
				}
			}
			if status == "error" || status == "shutdown" {
				llog.Error("interrupt by Webs: " + status)
				interrupt = true
			}

		case <-c:
			interrupt = true
		}

		if interrupt {
			llog.Warn("wols shutting down.")
			break
		}

	}

}
