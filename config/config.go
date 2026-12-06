package config

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"wols/llog"

	"github.com/GuanceCloud/toml"
)

//go:embed sample.toml
var sampleToml []byte

type config struct {
	BroadcastPort  int    //default: 7
	BroadcastCycle int    //default: 3
	RecentsFile    string //default:
	Auth           auth
	Llog           llog.Llog
	Wols           struct {
		EnableWols bool //default: trur
		WolsPort   int  //default: 12307
	}
	Webs struct {
		EnableWebs bool   //default: true
		WebsAddr   string //default: 127.0.0.1
		WebsPort   int    //default: 7077
	}
}

var Cfg config

var (
	ExecPath   string
	BaseName   string
	ConfigFile string //default:
)

func init() {
	ExecPath, _ = os.Executable()
	ExecPath, _ = filepath.EvalSymlinks(ExecPath)
	BaseName = filepath.Base(strings.TrimSuffix(ExecPath, filepath.Ext(ExecPath)))
	ExecPath = strings.ReplaceAll(filepath.Dir(ExecPath), "\\", "/")
}

func (c *config) Load() error {
	var isChange = false

	ConfigFile = path.Join(HomePath, BaseName+".toml")

	_, err := os.Lstat(ConfigFile)
	if errors.Is(err, fs.ErrNotExist) {
		if err := os.WriteFile(ConfigFile, sampleToml, 0644); err != nil {
			return fmt.Errorf("create default profile %v", err)
		}
	}

	md, err := toml.DecodeFile(ConfigFile, &c)
	if err != nil {
		return err
	}

	if !md.IsDefined("BroadcastPort") {
		c.BroadcastPort = 7
	}
	if !md.IsDefined("BroadcastCycle") {
		c.BroadcastCycle = 3
	}
	if !md.IsDefined("RecentsFile") || c.RecentsFile == "" {
		c.RecentsFile = path.Join(HomePath, BaseName+".recent")
	}

	if !md.IsDefined("Auth", "Authentication") {
		println("Authentication")
		c.Auth.Authentication = false
	}
	if c.Auth.Authentication {
		if c.Auth.Username != "" && c.Auth.Password != "" {
			if !c.Auth.isBcryptHash() {
				c.Auth.Password = c.Auth.encodePassword()
				isChange = true
			}
		} else {
			return errors.New("username and password should be configured")
		}
	}

	if !md.IsDefined("Llog", "EnableLog") {
		c.Llog.EnableLog = true
	}
	if !md.IsDefined("Llog", "LogFile") || c.Llog.LogFile == "" {
		c.Llog.LogFile = path.Join(HomePath, BaseName+".log")
	}
	if !md.IsDefined("Llog", "LogLevel") {
		c.Llog.LogLevel = llog.LvlInfo
	}

	if !md.IsDefined("Wols", "EnableWols") {
		c.Wols.EnableWols = true
	}
	if !md.IsDefined("Wols", "WolsPort") {
		c.Wols.WolsPort = 12307
	}

	if !md.IsDefined("Webs", "EnableWebs") {
		c.Webs.EnableWebs = true
	}
	if !md.IsDefined("Webs", "WebsAddr") || c.Webs.WebsAddr == "" {
		c.Webs.WebsAddr = "127.0.0.1"
	}
	if !md.IsDefined("Webs", "WebsPort") {
		c.Webs.WebsPort = 7077
	}

	if isChange {
		cf, err := os.OpenFile(ConfigFile, os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		toml.NewEncoder(cf).EncodeWithComments(c, md)
		cf.Close()
	}

	return nil
}
