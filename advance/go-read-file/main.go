package main

import (
	"encoding/csv"
	"log"
	"os"
)

const csvFile = "test.csv"

func main() {

	reader, file, err := openCsvFile()
	defer file.Close()
	if err != nil {
		log.Fatal(err)
	}

	records, err := reader.ReadAll()
	if err != nil {
		log.Fatal(err)
	}

	for _, i := range records {
		log.Println(i)
	}

}

func openCsvFile() (*csv.Reader, *os.File, error) {
	log.Println("=> open csv file")

	f, err := os.Open(csvFile)
	if err != nil {
		return nil, nil, err
	}

	reader := csv.NewReader(f)
	return reader, f, nil
}
