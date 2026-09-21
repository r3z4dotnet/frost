package bot

import (
	"time"
)

func startBackgroundRoutines() {
	go func() {
		ticker := time.NewTicker(30 * time.Second)

		for range ticker.C {
			go getNetWorth()
		}
	}()
}
