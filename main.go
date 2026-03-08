package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
)

type Sale struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
	Total    float64 `json:"total_value"`
}

func main() {

	file, err := os.Open("sales.csv")

	if err != nil {
		log.Fatal("Error while reading the file", err)
	}

	// Closes the file
	defer file.Close()
	reader := csv.NewReader(file)

	records, err := reader.ReadAll()

	if err != nil {
		fmt.Println("Error reading records")
	}

	var Sales []Sale

	for i, row := range records {

		if i == 0 {
			continue
		}

		id, _ := strconv.Atoi(row[0])
		name := row[1]
		price, _ := strconv.ParseFloat(row[2], 64)
		quantity, _ := strconv.Atoi(row[3])
		total := price * float64(quantity)

		sale := Sale{
			ID:       id,
			Name:     name,
			Price:    price,
			Quantity: quantity,
			Total:    total,
		}

		Sales = append(Sales, sale)
	}

	sales_json, _ := json.MarshalIndent(Sales, "", "\t")

	err = os.WriteFile("output.json", sales_json, 0644)

	// file.Write(sales_json)

}
