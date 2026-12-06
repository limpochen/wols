package webs

import (
	"net"
	"net/http"
	"strconv"
	"wols/config"
	"wols/llog"
)

func WEBServ(ch chan string) {
	var srv http.Server
	var ln net.Listener
	var err error

	mux := http.NewServeMux()

	mux.HandleFunc("/opt/", basicAuth(respOpt))
	mux.HandleFunc("/recents", basicAuth(putJson))
	mux.HandleFunc("/", basicAuth(respStatic))

	srv.Addr = net.JoinHostPort(config.Cfg.Webs.WebsAddr, strconv.Itoa(config.Cfg.Webs.WebsPort))
	srv.Handler = mux

	if ln, err = net.Listen("tcp", srv.Addr); err != nil {
		llog.Error("Web service: " + err.Error())
		ch <- "error"
		return
	}
	defer ln.Close()

	llog.Debug("http listen: " + srv.Addr)
	ch <- "ok"

	err = srv.Serve(ln)
	if err != nil && err != http.ErrServerClosed {
		llog.Error("Web service: " + err.Error())
		ch <- "error"
	} else {
		// err is nil on a normal return; only ErrServerClosed carries a message worth logging
		if err != nil {
			llog.Info("Web service shutdown: " + err.Error())
		} else {
			llog.Info("Web service shutdown")
		}
		ch <- "shutdown"
	}
}

func basicAuth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !config.Cfg.Auth.RequireAuth() {
			next.ServeHTTP(w, r)
			return
		}
		username, password, ok := r.BasicAuth()
		if ok && config.Cfg.Auth.AuthUser(username, password) {
			next.ServeHTTP(w, r)
			return
		}

		llog.Debug("Received wrong username or password")
		w.Header().Set("WWW-Authenticate", `Basic realm="restricted", charset="UTF-8"`)
		http.Error(w, "401: Unauthorized>", http.StatusUnauthorized)
	})
}
