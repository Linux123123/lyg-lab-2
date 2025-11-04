package Data

type ServerData struct {
	Location string  `json:"location"`
	Uptime   int     `json:"uptime"`
	Load     float64 `json:"load"`
}

type ServerDataWithComputed struct {
	ServerData
	WorkerID    int
	Reliability float64
}

type JsonData struct {
	Servers []ServerData `json:"servers"`
}
