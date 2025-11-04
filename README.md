# Channel Communication

```
Main ──dataChan──► DataManager ◄──workRequestChan── Workers
                        │                              │
                        └──► worker channels ──────────┘
                        
Workers ──resultsChan──► ResultsManager ──finalResultsChan──► Main
```

## Channels

**dataChan** - Main sends raw data to DataManager

**workRequestChan** - Workers send their channel to request work (channel of channels)

**worker channels** - DataManager sends data items to specific workers

**resultsChan** - Workers send processed results (if reliability > threshold)

**finalResultsChan** - ResultsManager sends sorted results back to Main

## Flow

1. Main sends all data → DataManager
2. Worker creates channel, sends it via workRequestChan
3. DataManager sends data item on worker's channel
4. Worker processes, sends result → ResultsManager (if valid)
5. ResultsManager maintains sorted list
6. When done, DataManager closes worker channels, then resultsChan
7. ResultsManager sends final sorted list → Main
