package Data

import (
	"encoding/json"
	"os"
)

func GetData() ([]ServerData, error) {
	rawData, err := os.ReadFile(InputFileName)
	if err != nil {
		return nil, err
	}

	data := JsonData{}

	err = json.Unmarshal(rawData, &data)
	if err != nil {
		return nil, err
	}

	return data.Servers, nil
}
