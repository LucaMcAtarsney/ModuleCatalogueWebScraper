package main

import (
	"bytes"
    "encoding/csv"
    "fmt"
    "io"
    "os"
)

var records [][]string

func main() {
    data, err := readCSVFile("products.csv")
    if err!= nil {
        fmt.Println("Error reading file:", err)
        return
    }
    reader, err := parseCSV(data)
    if err!= nil {
        fmt.Println("Error creating CSV reader:", err)
        return
    }
    processCSV(reader)
}

func readCSVFile(filename string) ([]byte, error) {
    f, err := os.Open(filename)
    if err!= nil {
        return nil, err
    }
    defer f.Close()
    data, err := io.ReadAll(f)
    if err!= nil {
        return nil, err
    }
    return data, nil
}

func parseCSV(data []byte) (*csv.Reader, error) {
    reader := csv.NewReader(bytes.NewReader(data))
    return reader, nil
}

func processCSV(reader *csv.Reader) {

	// create file

    for {
        record, err := reader.Read()
        if err == io.EOF {
            break
        } else if err!= nil {
            fmt.Println("Error reading CSV data:", err)
            break
        }
        fmt.Println(record)

		// add to list
		records = append(records,record)
	}

	createFile()
}

func createFile() {

	filename := "cleanedProducts.csv"
	file, err := os.Create(filename)
    if err != nil {
        fmt.Println("Error creating CSV file:", err)
        return
    }

	defer file.Close()

	// initialize a writer class
	writer := csv.NewWriter(file)
	defer writer.Flush()

	// write the header row
	writer.Write([]string{"Name", "Price", "Image URL","Category","Sub Category"})

	// write the product details
	for _, product := range records {

		if wanted(product) {
			writer.Write([]string{product[0], product[1], product[2], product[3], product[4]})
		}
		
	}
	fmt.Println("Product details exported to", filename)


}

func wanted(product []string) bool {

	switch product[2] {
	case "food-cupboard":
		return true
	case "fresh-food":
		return true
	case "frozen-food":
		return true
	case "drinks":
		return true
	case "chilled-food":
		return true
	case "alcohol":
		return true
	case "home-cleaning":
		return true
	case "bakery":
		return true
	case "summer-range":
		return true
	default:
		return false
	}

}