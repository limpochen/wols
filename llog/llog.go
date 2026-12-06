package llog

import (
	"io"
	"log"
	"os"
)

const (
	LvlDebug = iota + 1
	LvlInfo
	LvlWarn
	LvlError
	LvlPanic
	LvlFetal
)

type Llog struct {
	EnableLog bool   //default: true
	LogFile   string //default:
	LogLevel  int    //default: info
}

var ll Llog

func InitLlog(l Llog) {
	ll = l
}

func (l *Llog) LevelLog(level int, logString string) error {
	if l.EnableLog {
		logFile, err := os.OpenFile(l.LogFile, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
		if err != nil {
			return err
		}
		log.SetOutput(io.MultiWriter(os.Stderr, logFile))
		defer logFile.Close()
	}

	lvl := []string{"DEBUG", "INFO", "WARN", "ERROR", "PANIC", "FETAL"}
	log.Printf("[%v] %v\n", lvl[level-1], logString)
	return nil
}

func Debug(String string) {
	if ll.LogLevel <= LvlDebug {
		ll.LevelLog(LvlDebug, String)
	}
}

func Info(String string) {
	if ll.LogLevel <= LvlInfo {
		ll.LevelLog(LvlInfo, String)
	}
}

func Warn(String string) {
	if ll.LogLevel <= LvlWarn {
		ll.LevelLog(LvlWarn, String)
	}
}

func Error(String string) {
	if ll.LogLevel <= LvlError {
		ll.LevelLog(LvlError, String)
	}
}

func Panic(String string) {
	if ll.LogLevel <= LvlPanic {
		ll.LevelLog(LvlPanic, String)
	}
}

func Fetal(String string) {
	if ll.LogLevel <= LvlFetal {
		ll.LevelLog(LvlFetal, String)
	}
}
