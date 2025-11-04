package ResultsManager

import (
	"lab_2/Data"
	"log"
	"sort"
)

func Run(resultsIn <-chan Data.ServerDataWithComputed, finalResultsOut chan<- []Data.ServerDataWithComputed) {
	var collectedResults []Data.ServerDataWithComputed

	log.Println("ResultsManager started")

	for result := range resultsIn {
		insertIndex := sort.Search(len(collectedResults), func(i int) bool {
			return collectedResults[i].Reliability < result.Reliability
		})

		collectedResults = append(collectedResults, Data.ServerDataWithComputed{})
		copy(collectedResults[insertIndex+1:], collectedResults[insertIndex:])
		collectedResults[insertIndex] = result

		log.Printf("ResultsManager: Inserted result for '%s' (total: %d)",
			result.Location, len(collectedResults))
	}
	log.Println("ResultsManager: Results channel closed. All results received and sorted.")

	finalResultsOut <- collectedResults
	log.Println("ResultsManager: Sent final list to main.")
}
