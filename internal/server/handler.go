package server

import (
	"fmt"
	"mockify/internal/config"
	"net/http"
	"time"
)

var activeScenario = "normal"

func SetScenatio(s string) {
	activeScenario = s
}

func GetScenario() string {
	return activeScenario
}

func makeHandler(route config.Route, configDir string, globalDelay int) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		dealy := route.Delay
		if dealy == 0 {
			dealy = globalDelay
		}

		if activeScenario == "slow" && dealy < 1500 {
			dealy = 1500
		}

		if dealy > 0 {
			time.Sleep(time.Duration(dealy) * time.Millisecond)
		}

		response := route.Response
		if activeScenario != "normal" && route.Scenario != nil {
			if scenarioResp, ok := route.Scenario[activeScenario]; ok {
				response = scenarioResp
			}
		}

		fmt.Println(response)
	}

}
