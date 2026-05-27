package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

var timestampRegex = regexp.MustCompile(`_\d{4}_\d{4}_\d{6}`)
var cachedFiles = make(map[string]bool)
var cacheMutex sync.Mutex

func countFiles() int {
	files, err := os.ReadDir(".")
	if err != nil {
		return 0
	}
	count := 0
	for _, f := range files {
		if !f.IsDir() {
			count++
		}
	}
	return count
}

func main() {
	waitTime := flag.Int("wait", 5, "Wait time in seconds before renaming")
	timeFormat := flag.String("format", "2006_0102_150405", "Timestamp format")
	duration := flag.Int("duration", 0, "Duration to watch in seconds (0 for indefinite)")
	flag.Parse()

	files, err := os.ReadDir(".")
	if err != nil {
		log.Fatal(err)
	}

	for _, f := range files {
		if !f.IsDir() {
			cachedFiles[f.Name()] = true
		}
	}

	if len(cachedFiles) > 1000 {
		fmt.Println("Error: too many files in directory. Exiting.")
		os.Exit(1)
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	done := make(chan bool)
	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				// Log the event operation and name
				fmt.Printf("Event: %s %s\n", event.Op, event.Name)

				if event.Has(fsnotify.Create) {
					// Ignore directories
					info, err := os.Stat(event.Name)
					if err != nil {
						continue
					}
					if info.IsDir() {
						continue
					}

					cacheMutex.Lock()
					if cachedFiles[filepath.Base(event.Name)] {
						fmt.Printf("File %s is in cache, skipping\n", event.Name)
						cacheMutex.Unlock()
						continue
					}
					cacheMutex.Unlock()

					// Calculate new name
					ext := filepath.Ext(event.Name)
					base := strings.TrimSuffix(filepath.Base(event.Name), ext)
					dir := filepath.Dir(event.Name)
					timestamp := time.Now().Format(*timeFormat)
					newName := fmt.Sprintf("%s_%s%s", base, timestamp, ext)
					newPath := filepath.Join(dir, newName)

					// Add new path to cache BEFORE renaming
					cacheMutex.Lock()
					cachedFiles[filepath.Base(newPath)] = true
					fmt.Printf("Added %s to cache\n", filepath.Base(newPath))
					cacheMutex.Unlock()

					// Check file limit
					if countFiles() > 1000 {
						fmt.Println("Error: too many files in directory. Exiting.")
						os.Exit(1)
					}

					// Process file renaming in a goroutine to avoid blocking watcher
					go func(oldPath, newPath string) {
						fmt.Printf("Scheduled rename: %s -> %s (after %ds)\n", oldPath, newPath, *waitTime)
						time.Sleep(time.Duration(*waitTime) * time.Second)
						renameFileWithNewPath(oldPath, newPath)
					}(event.Name, newPath)
				} else if event.Has(fsnotify.Rename) {
					fmt.Printf("Rename event detected: %s\n", event.Name)
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Println("error:", err)
			}
		}
	}()

	pwd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	err = watcher.Add(pwd)

	fmt.Println("Watching current directory...")

	if *duration > 0 {
		go func() {
			time.Sleep(time.Duration(*duration) * time.Second)
			fmt.Println("Duration reached. Stopping...")
			close(done)
		}()
	}

	<-done
}

func renameFileWithNewPath(path string, newPath string) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Printf("File %s no longer exists, skipping rename\n", path)
		return
	}

	// Avoid renaming if the original file already has a timestamp-like suffix
	baseOriginal := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if timestampRegex.MatchString(baseOriginal) {
		fmt.Printf("File %s already has a timestamp, skipping rename\n", filepath.Base(path))
		return
	}

	maxRetries := 5
	retryDelay := 60 // seconds

	var err error
	for i := 0; i <= maxRetries; i++ {
		err = os.Rename(path, newPath)
		if err == nil {
			fmt.Printf("Renamed: %s -> %s\n", path, filepath.Base(newPath))
			return
		}

		if i < maxRetries {
			fmt.Printf("Warning: failed to rename %s to %s: %v. Retrying in %d seconds...\n", path, filepath.Base(newPath), err, retryDelay)
			time.Sleep(time.Duration(retryDelay) * time.Second)
			retryDelay *= 2
		} else {
			fmt.Printf("Error: failed to rename %s to %s after %d attempts: %v. Stopping program.\n", path, filepath.Base(newPath), maxRetries, err)
			os.Exit(1)
		}
	}
}
