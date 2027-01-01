package main

import (
  "fmt"
  "net/http"
  "io"
	// "errors"
	"encoding/json"
)

func commandMapb(cfg *config) error {
	type LocationArea struct {
		Name	string `json:"name"`
		URL		string `json:"url"`
	}

	type Location struct {
		Count				int `json:"count"`
		Next				string `json:"next"`
		Previous		string `json:"previous"`
		Results			[]LocationArea `json:"results"`
	}
	
	defaultUrl := "https://pokeapi.co/api/v2/location-area/" 

	url := cfg.nextLoc

	if url == nil {
		fmt.Println("The start of the list!")
		url = &defaultUrl
	}

  req, err := http.NewRequest("GET", *url, nil)
	if err != nil {
		return fmt.Errorf("failed to get request: %v", err)
	}

  res, _ := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to get result: %v", err)
	}

  defer res.Body.Close()
  body, _ := io.ReadAll(res.Body)

	var dat Location

	json.Unmarshal(body, &dat)
	
	fmt.Println(dat.Next, dat.Previous)
	// for _, area := range dat.Results {
		// fmt.Println(area.Name)
		// }

	if &dat.Previous != nil {
		cfg.nextLoc	= &dat.Previous
	}
	if &dat.Next != nil {
		cfg.prevLoc = &dat.Next
	}

	return nil
  }
