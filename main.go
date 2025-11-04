package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Weather struct {
	Timezone		string		`json:"timezone"`
	HourlyUnits	struct {
		Temperature	string	`json:"temperature_2m"`
	}	`json:"hourly_units"`
	
	Hourly	struct {
		Time []string					`json:"time"`
		Temperature []float32 `json:"temperature_2m"`
	} `json:"hourly"`
}

func (w *Weather) ImportRespBody(respBody []byte) {
	err := json.Unmarshal(respBody, w)
	handleError(err)
}

func (w *Weather) Print(index int) {
	fmt.Printf(
		"weather API\ntimezone:\t%v\ntime:\t\t%v\ntemperature:\t%v%v\n",
		(*w).Timezone,
		(*w).Hourly.Time[index],
		(*w).Hourly.Temperature[index],
		(*w).HourlyUnits.Temperature,
	)
}

func handleError(err error) {
	if err != nil {
		fmt.Printf("error: %v\n",err)
		os.Exit(1)
	}
}

func getApiLink(filename string) (output string) {
	bytes, err := os.ReadFile(filename)
	handleError(err)
	l := len(bytes)
	output = string(bytes[0:l-1])
	return
}

func getRespBody(link string) (respBody []byte,err error) {
	resp,err := http.Get(link)
	handleError(err)
	defer resp.Body.Close()
	handleError(err)
	respBody,err = io.ReadAll(resp.Body)
	handleError(err)
	return
}

func main() {
	var data Weather
	apiLink := getApiLink("weather_api.txt")
	
	respBody,err := getRespBody(apiLink)
	data.ImportRespBody(respBody)
	handleError(err)
	data.Print(32)
}
