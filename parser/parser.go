package parser

import (
	"bytes"
	"database/sql"
	"errors"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/Tao309/go-product-monitor/models"
)

type Parser interface {
	Parse(html []byte) ([]models.Product, error)
}

func Parse(bytesContent []byte) (p []models.ParsedProduct, ids []string, e error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(bytesContent))
	if err != nil {
		log.Fatal(err)
	}

	length := doc.Find(".catalog_block.items .item_block").Length()

	if length <= 0 {
		return nil, nil, errors.New("failed to find catalog items")
	}

	parsedProducts := make([]models.ParsedProduct, 0, length)
	parsedProductsIds := make([]string, 0, length)

	shopUrl := os.Getenv("SHOP_01_URL")

	doc.Find(".catalog_block.items .item_block").Each(func(i int, item *goquery.Selection) {
		imageField := item.Find(".thumb")

		productUrl, ok := imageField.Attr("href")
		if !ok {
			log.Println("failed to find product url")
			return
		}

		productUrl = strings.TrimSpace(productUrl)

		imageUrl, exists := imageField.Find("img").First().Attr("data-src")
		if !exists || imageUrl == "" {
			imageUrl, _ = imageField.Find("img").First().Attr("src")
		}

		if imageUrl != "" {
			imageUrl = shopUrl + imageUrl
		}

		var productId string
		if productUrl != "" {
			parts := strings.Split(strings.Trim(productUrl, "/"), "/")
			productId = parts[len(parts)-1]
		}

		if productId == "" {
			log.Println("failed to find product id")
			return
		}

		var productPrice float64
		priceText := item.Find(".price_value").First().Text()
		priceText = strings.ReplaceAll(priceText, ".", "")

		productPrice, err := strconv.ParseFloat(priceText, 64)
		if err != nil {
			productPrice = 0
		}

		nameField := item.Find(".item-title span").Text()

		parsedProduct := models.ParsedProduct{
			ProductId: productId,
			Title:     strings.TrimSpace(nameField),
			Image: sql.NullString{
				String: imageUrl,
				Valid:  true,
			},
			Url: sql.NullString{
				String: shopUrl + productUrl,
				Valid:  true,
			},
			Price: productPrice,
		}

		if strings.TrimSpace(productId) == "" {
			return
		}

		parsedProducts = append(parsedProducts, parsedProduct)
		parsedProductsIds = append(parsedProductsIds, productId)
	})

	return parsedProducts, parsedProductsIds, nil
}
