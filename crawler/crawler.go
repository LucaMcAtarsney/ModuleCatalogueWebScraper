package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"github.com/gocolly/colly"
)

var visitedurls = make(map[string] bool)
var category string
var subCategory string

// define a struct to store product details
type Product struct {
    Name     string
    Price    string
    ImageURL string
	Category string
	SubCategory string
}

// declare a slice to store the products
var products []Product


func main() {
	// seed url
	seedurl := "https://www.aldi.co.uk"

	// call crawl
	crawl(seedurl,0)
}

func crawl(currenturl string, maxdepth int) {

	// create a new collector
	c := colly.NewCollector(
		colly.AllowedDomains("www.aldi.co.uk"),
		colly.MaxDepth(maxdepth),
	)

	//extract and log the page title
	c.OnHTML("title",func(e *colly.HTMLElement){
		fmt.Println("Page Title:", e.Text)
	})


	c.OnHTML("div.product-tile", func(e *colly.HTMLElement) {
        // retrieve product name, price, and images
        productName := e.ChildText("div.product-tile__name")
        productPrice := e.ChildText("span.base-price__regular")
        imageURL := e.ChildAttr(".base-image", "src")
       
        // create a new product instance and add it to the slice
        product := Product{
            Name: productName,
            Price: productPrice,
            ImageURL: imageURL,
			Category: category,
			SubCategory: subCategory,
        }
       
        products = append(products, product)
        // log product details
        fmt.Printf("Product Name: %s\nProduct Price: %s\nImage URL: %s\nCategory: %s\nSub Category: %s\n", productName, productPrice, imageURL,category, subCategory)     
    })

	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
        // get absolute URL
        link := e.Request.AbsoluteURL(e.Attr("href"))
        // check if current URL has already been visited
        if link != "" && !visitedurls[link] {

			start := strings.Index(link,"products/")
			if start == -1 {
				category = "N/A"
			} else {
				substr := link[start:]
				parts := strings.Split(substr,"/")
				category = parts[1]
				subCategory = parts[2]
			}

			if category == "" {
				category = "N/A"
			}
			if subCategory == "" || subCategory == "k" {
				subCategory = "N/A"
			}

            // add current URL to visitedURLs
            visitedurls[link] = true
            fmt.Println("Found link:", link)
            // visit current URL
            e.Request.Visit(link)
        }
    })

	// add the OnScraped callback to define actions after extracting data.
    c.OnScraped(func(r *colly.Response) {
        fmt.Println("Data extraction complete", r.Request.URL)
        // Export the collected products to a CSV file after scraping
        exportToCSV("products.csv")
    })

	c.OnRequest(func(r *colly.Request){
		fmt.Println("Crawling", r.URL)
	})

	// handle request errors
	c.OnError(func(e *colly.Response, err error){
		fmt.Println("Request URL:", e.Request.URL, "failed with response:", e, "\nError:", err)
	})

	// visit the seed URL
	err := c.Visit(currenturl)
	if err != nil {
		fmt.Println("Error visiting page:", err)
	}

}

// function to export scraped data to CSV
func exportToCSV(filename string) {
    // open a CSV file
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
    for _, product := range products {
        writer.Write([]string{product.Name, product.Price, product.Category, product.SubCategory, product.ImageURL})
    }
    fmt.Println("Product details exported to", filename)
}
