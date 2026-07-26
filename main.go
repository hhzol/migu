package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	port := "6699"
	if p := os.Getenv("mport"); p != "" {
		port = p
	}

	updateIntervalHours := 1
	if intervalStr := os.Getenv("programInfoUpdateInterval"); intervalStr != "" {
		if val, err := strconv.Atoi(intervalStr); err == nil && val > 0 {
			updateIntervalHours = val
		}
	}

	if err := os.MkdirAll("files", 0755); err != nil {
		log.Fatalf("Failed to create files directory: %v", err)
	}

	go startCronTask(updateIntervalHours)

	http.HandleFunc("/", handler)

	fmt.Printf("Migu Go server starting on port: %s (Update interval: %d hours)\n", port, updateIntervalHours)
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}

func startCronTask(intervalHours int) {
	hoursCounter := 0

	fmt.Printf("[%s] Starting data initialization...\n", time.Now().Format("2006-01-02 15:04:05"))
	if err := Update(hoursCounter); err != nil {
		fmt.Printf("Data initialization failed: %v\n", err)
	} else {
		fmt.Println("Data initialization completed!")
	}

	ticker := time.NewTicker(time.Duration(intervalHours) * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		hoursCounter += intervalHours
		fmt.Printf("[%s] Updating files... Uptime: %d hours\n", time.Now().Format("2006-01-02 15:04:05"), hoursCounter)

		if err := Update(hoursCounter); err != nil {
			fmt.Printf("File update failed: %v\n", err)
		} else {
			fmt.Println("File update completed!")
		}
	}
}