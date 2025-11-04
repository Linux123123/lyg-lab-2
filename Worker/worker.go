package Worker

import (
	"lab_2/Data"
	"log"
	"math"
)

func performComplexCalculation(data Data.ServerData) float64 {
	reliability := 0.5

	for i := 0; i < Data.WorkerIterations; i++ {
		factor1 := math.Sin(float64(data.Uptime) / 1000.0 * float64(i))
		factor2 := math.Cos(data.Load * float64(i))

		reliability = math.Abs(math.Sin(reliability + factor1 - factor2))
	}

	return reliability * 100.0
}

func Work(
	id int,
	workRequestChan chan<- chan Data.ServerData,
	resultChan chan<- Data.ServerDataWithComputed,
) {
	log.Printf("Worker %d started", id)

	for {
		workerChan := make(chan Data.ServerData)

		workRequestChan <- workerChan

		item, ok := <-workerChan
		if !ok {
			log.Printf("Worker %d: Work channel closed. Shutting down.", id)
			return
		}

		log.Printf("Worker %d: Received work for '%s', processing...", id, item.Location)

		computedValue := performComplexCalculation(item)

		if computedValue > Data.AcceptableReliability {
			result := Data.ServerDataWithComputed{
				ServerData:  item,
				WorkerID:    id,
				Reliability: computedValue,
			}

			resultChan <- result
			log.Printf("Worker %d: Processed '%s', reliability %.4f... ADDED",
				id, item.Location, computedValue)
		} else {
			log.Printf("Worker %d: Processed '%s', reliability %.4f... REJECTED",
				id, item.Location, computedValue)
		}
	}
}
