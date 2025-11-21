package log

import (
	"io"
	"log"
	"os"
)

var (
	Logger    *log.Logger
	DebugMode bool
)

func Init(json bool, level string) {
	var out io.Writer = os.Stdout

	if json {
		Logger = log.New(out, "", 0)
	} else {
		Logger = log.New(out, "[bridge] ", log.LstdFlags|log.Lmicroseconds)
	}

	if level == "debug" {
		DebugMode = true
	}
}

func Info(msg string, kv ...interface{}) {
	if Logger != nil {
		Logger.Println(append([]interface{}{"INFO:", msg}, kv...)...)
	}
}

func Debug(msg string, kv ...interface{}) {
	if DebugMode && Logger != nil {
		Logger.Println(append([]interface{}{"DEBUG:", msg}, kv...)...)
	}
}

func Error(msg string, kv ...interface{}) {
	if Logger != nil {
		Logger.Println(append([]interface{}{"ERROR:", msg}, kv...)...)
	}
}
