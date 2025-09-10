package example

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/KunalDuran/devstat"
)

func main() {
	endpoint := "http://localhost:8080/device-info"
	devstat.Stats()
	for {
		<-time.After(1 * time.Minute)
		statsData, err := devstat.Stats()
		if err != nil {
			log.Println("Error fetching stats: ", err)
			continue
		}
		jsonData, err := json.Marshal(statsData)
		if err != nil {
			log.Println("Error converting stats to json: ", err)
			continue
		}
		_, _, err = devstat.WebRequest(http.MethodPost, endpoint, string(jsonData))
		if err != nil {
			log.Println("Error sending stats to endpoint: ", err)
			continue
		}
	}
}

func Start(endpoint string) {

}
