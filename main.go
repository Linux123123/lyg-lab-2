package main

import (
	"fmt"
	"lab_2/Data"
	"lab_2/DataManager"
	"lab_2/ResultsManager"
	"lab_2/Worker"
	"log"
	"os"
	"runtime"
	"time"
)

func main() {
	log.Printf("Reading data from %s", Data.InputFileName)

	data, err := Data.GetData()
	if err != nil {
		panic(err)
	}

	log.Printf("Successfully read %d entries", len(data))

	workerCount := len(data) / 4
	if workerCount < 2 {
		workerCount = 2
	}
	if workerCount > runtime.NumCPU() {
		workerCount = runtime.NumCPU()
	}

	dataManagerSize := len(data) / 2
	if dataManagerSize < 1 {
		dataManagerSize = 1
	}

	log.Printf("Starting %d workers with DataManager capacity of %d", workerCount, dataManagerSize)

	dataChan := make(chan Data.ServerData)
	workRequestChan := make(chan chan Data.ServerData)
	resultsChan := make(chan Data.ServerDataWithComputed)
	finalResultsChan := make(chan []Data.ServerDataWithComputed)

	go ResultsManager.Run(resultsChan, finalResultsChan)
	go DataManager.Run(dataChan, workRequestChan, resultsChan, dataManagerSize, workerCount)

	start := time.Now()

	log.Printf("Main: Launching %d workers.\n", workerCount)
	for i := 0; i < workerCount; i++ {
		go Worker.Work(i, workRequestChan, resultsChan)
	}

	log.Println("Main: Starting to send data to DataManager...")
	for _, entry := range data {
		dataChan <- entry
	}
	log.Println("Main: Finished sending data to DataManager")
	close(dataChan)

	log.Println("Main: Waiting for final results from ResultsManager...")
	finalResults := <-finalResultsChan
	elapsed := time.Since(start)
	log.Printf("All work finished in %.4f seconds", elapsed.Seconds())

	log.Printf("Writing %d filtered and sorted results to '%s'...", len(finalResults), Data.OutputFileName)

	err = os.MkdirAll("Results", 0755)
	if err != nil {
		log.Fatalf("FATAL: Failed to create Results directory: %v", err)
	}

	outFile, err := os.Create(Data.OutputFileName)
	if err != nil {
		log.Fatalf("FATAL: Failed to create result file: %v", err)
	}
	defer func(outFile *os.File) {
		_ = outFile.Close()
	}(outFile)

	_, _ = fmt.Fprintln(outFile, "---------------------------------------------------------------------")
	_, _ = fmt.Fprintf(outFile, "| %-20s | %-10s | %-10s | %-15s |\n", "Location", "Uptime (h)", "Load", "Reliability (%)")
	_, _ = fmt.Fprintln(outFile, "---------------------------------------------------------------------")

	for _, res := range finalResults {
		_, _ = fmt.Fprintf(outFile, "| %-20s | %-10d | %-10.2f | %-15.4f |\n",
			res.Location,
			res.Uptime,
			res.Load,
			res.Reliability)
	}
	_, _ = fmt.Fprintln(outFile, "---------------------------------------------------------------------")

	log.Println("Program completed successfully.")
}
