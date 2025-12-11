package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type MarketStruct []struct {
	ProxyWallet           string  `json:"proxyWallet"`
	Side                  string  `json:"side"`
	Asset                 string  `json:"asset"`
	ConditionID           string  `json:"conditionId"`
	Size                  float64 `json:"size"`
	Price                 float64 `json:"price"`
	Timestamp             int     `json:"timestamp"`
	Title                 string  `json:"title"`
	Slug                  string  `json:"slug"`
	Icon                  string  `json:"icon"`
	EventSlug             string  `json:"eventSlug"`
	Outcome               string  `json:"outcome"`
	OutcomeIndex          int     `json:"outcomeIndex"`
	Name                  string  `json:"name"`
	Pseudonym             string  `json:"pseudonym"`
	Bio                   string  `json:"bio"`
	ProfileImage          string  `json:"profileImage"`
	ProfileImageOptimized string  `json:"profileImageOptimized"`
	TransactionHash       string  `json:"transactionHash"`
}

func fetchAndSaveCSV(conditionID string) error {
	url := fmt.Sprintf("https://data-api.polymarket.com/trades?limit=10000&takerOnly=false&market=%s", conditionID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("error making request: %v", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("error reading response: %v", err)
	}

	var marketData MarketStruct
	err = json.Unmarshal(body, &marketData)
	if err != nil {
		return fmt.Errorf("error unmarshaling JSON: %v", err)
	}

	if len(marketData) == 0 {
		fmt.Printf("No data for condition ID %s\n", conditionID)
		return nil
	}

	// Get event slug from first item
	eventSlug := marketData[0].EventSlug
	if eventSlug == "" {
		eventSlug = "unknown"
	}

	// Local data dir
	dataDir := "data"
	os.MkdirAll(dataDir, 0755)

	// Create CSV file
	csvPath := filepath.Join(dataDir, eventSlug+".csv")
	file, err := os.Create(csvPath)
	if err != nil {
		return fmt.Errorf("error creating CSV file: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"trader_id", "Side", "Asset", "event_id", "shares", "Price", "trade_value",
		"Timestamp", "Title", "Slug", "Icon", "EventSlug", "Outcome",
		"OutcomeIndex", "Name", "Pseudonym", "Bio", "ProfileImage",
		"ProfileImageOptimized", "trade_id",
	}
	writer.Write(header)

	// Write data rows
	for _, item := range marketData {
		row := []string{
			item.ProxyWallet,
			item.Side,
			item.Asset,
			item.ConditionID,
			fmt.Sprintf("%.6f", item.Size),
			fmt.Sprintf("%.6f", item.Price),
			fmt.Sprintf("%.6f", item.Size*item.Price),
			fmt.Sprintf("%d", item.Timestamp),
			item.Title,
			item.Slug,
			item.Icon,
			item.EventSlug,
			item.Outcome,
			fmt.Sprintf("%d", item.OutcomeIndex),
			item.Name,
			item.Pseudonym,
			item.Bio,
			item.ProfileImage,
			item.ProfileImageOptimized,
			item.TransactionHash,
		}
		writer.Write(row)
	}

	fmt.Printf("CSV file created: %s\n", csvPath)
	return nil
}

func main() {
	conditionIDs := []string{
		"0xb88ef67c9f6c35e19ec54eb1d087f8f2a63b5914ef4b940a31925f4317b17df6", // AAPL
		"0x5763681ebcb17c604500b598e836a9bc3e1b0c75f2409b60f1fcbd0446303683", // META Dec 8
		"0x03376c38887c941fea12bf17923fdf812cb206bfe831e8ec4e9c1cc77e50e331", // TSLA
		"0x4e90c46e57df72ddb56a2b8a55ddd90bcef223f29d71b2ef414d61cd78c488e9", // MSFT
		"0x6d249913f67f5b4aa405810db698d5074eed28675da6f68ce5db94453f58cc45", // META Dec 10
		"0x67d81cb8f45a532679ba15705349376e523c318a2af2320f44cde8c4266a6e79", // META Dec 5
		"0xfdaa13e112697c9b2dad2b68de0af36e12479c1b63f9dc1f16f309fba3a9bc19", // META Dec 4
		"0x8f4968cc0faff250915acea3ba16d2ed114c0b1ca37eb8e112522686fd864544", // META Dec 3
		"0x9b7593fb06d1b4f775be6dceb47ecfea707fbc37d74c3219cc58f0de4e96c77c", // META Dec 2
		"0x6d17c4fb6c6ba4c6a06798fc47df10fa731f30c401436a0649176a2ecc840e0a", // META Dec 1

	}

	for _, conditionID := range conditionIDs {
		fmt.Printf("Processing condition ID: %s\n", conditionID)
		if err := fetchAndSaveCSV(conditionID); err != nil {
			fmt.Printf("Error processing condition ID %s: %v\n", conditionID, err)
		}
	}

	fmt.Println("All condition IDs processed")
}
