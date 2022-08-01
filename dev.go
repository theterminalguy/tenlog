package tenlog

import (
	"fmt"
	"log"
	"os"
	"time"
)

type localConfig struct {
	path string
}

func NewDevLogger(path string) *localConfig {
	return &localConfig{
		path: path,
	}
}

func (dev *localConfig) Write(l string) {
	if dev.path == "" {
		log.Panic("logger filepath cannot be empty")
	}
	// If the file doesn't exist, create it, or append to the file
	f, err := os.OpenFile(dev.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	// Add log time
	t := time.Now().Format(time.RFC3339)
	addtm := fmt.Sprintf("[%s]: %v", t, l)
	_, err = f.Write([]byte(addtm))
	if err != nil {
		log.Fatal(err)
	}
	// Append new line to each log
	_, err = f.WriteString("\n")
	if err != nil {
		log.Fatal(err)
	}
	f.Close()
}
