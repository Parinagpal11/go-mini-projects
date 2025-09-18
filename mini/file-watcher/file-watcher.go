package main

import (
	"fmt"
	"log"

	"github.com/fsnotify/fsnotify"
)

func main() {
	// Create new watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	done := make(chan bool)

	// Goroutine to handle events
	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				fmt.Println("📂 Event:", event)
				if event.Op&fsnotify.Write == fsnotify.Write {
					fmt.Println("✏️ File modified:", event.Name)
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				fmt.Println("⚠️ Error:", err)
			}
		}
	}()

	// Watch current folder
	err = watcher.Add(".")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("👀 Watching current directory for changes...")
	<-done
}
