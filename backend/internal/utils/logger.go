package utils

import (
	"log"
	"os"
)

var Logger *log.Logger

func InitLogger() {
	Logger = log.New(os.Stdout, "[Auction] ", log.LstdFlags|log.Lshortfile)
}

func LogError(err error) {
	if Logger != nil {
		Logger.Printf("ERROR: %v\n", err)
	}
}

func LogInfo(message string) {
	if Logger != nil {
		Logger.Printf("INFO: %s\n", message)
	}
}

