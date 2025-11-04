package DataManager

import (
	"lab_2/Data"
	"log"
)

func Run(
	input <-chan Data.ServerData,
	workRequests <-chan chan Data.ServerData, // Receives channels from workers
	resultChan chan<- Data.ServerDataWithComputed,
	maxBufferSize int,
	workerCount int,
) {
	var buffer []Data.ServerData
	inputOpen := true
	workersClosed := 0

	for {
		var dataGetInputChat <-chan Data.ServerData
		var dataSendInputChan <-chan chan Data.ServerData
		var nextItem Data.ServerData

		// We can receive from the input channel if it's still open AND our buffer is not full.
		if inputOpen && len(buffer) < maxBufferSize {
			dataGetInputChat = input
		}

		// We can send to a worker if we have items in the buffer.
		if len(buffer) > 0 {
			nextItem = buffer[0]
			dataSendInputChan = workRequests
		}

		// If input is closed and buffer is empty, we can still accept work requests to close them.
		if !inputOpen && len(buffer) == 0 {
			dataSendInputChan = workRequests

			// Shutdown condition: input closed, buffer empty, and all workers have been closed.
			if workersClosed == workerCount {
				close(resultChan)
				log.Println("DataManager: Input closed, buffer empty, and no waiting workers. Shutting down.")
				return
			}
		}

		select {
		case item, ok := <-dataGetInputChat:
			if !ok {
				inputOpen = false
				log.Println("DataManager: Main input channel closed. No new data will arrive.")
			} else {
				buffer = append(buffer, item)
				log.Printf("DataManager: Received item. Buffer size: %d/%d",
					len(buffer), maxBufferSize)
			}

		case workerChan := <-dataSendInputChan:
			if !inputOpen && len(buffer) == 0 {
				close(workerChan)
				workersClosed++
				log.Println("DataManager: Worker requested work, but all work is done. Closed worker's channel.")
			} else {
				workerChan <- nextItem
				buffer = buffer[1:]
				log.Printf("DataManager: Worker added to queue. Buffer size: %d\n", len(buffer))
			}
		}
	}
}
