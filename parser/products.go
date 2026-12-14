package parser

import (
	"bytes"
	"database/sql"
	"errors"
	"log"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/Tao309/go-product-monitor/models"
)

func (p *Parser) getProductID(item *goquery.Selection) string {
	var productId string

	switch p.Config.Products.ID.Source {
	case "url":
		url, _ := getFieldValue(item, p.Config.Products.Url)

		if url != "" {
			parts := strings.Split(strings.Trim(url, "/"), "/")
			productId = parts[len(parts)-1]
		}

		return productId
	case "attribute":
		return productId
	}

	return productId
}

func (p *Parser) ParseProducts(shop *models.Shop, html []byte) ([]models.ParsedProduct, []string, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		log.Fatal(err)
	}

	length := doc.Find(p.Config.Products.Item).Length()

	if length <= 0 {
		return nil, nil, errors.New("failed to find catalog items")
	}

	parsedProducts := make([]models.ParsedProduct, 0, length)
	parsedProductsIds := make([]string, 0, length)

	shopUrl := shop.Config.Url

	doc.Find(p.Config.Products.Item).Each(func(i int, item *goquery.Selection) {
		productUrl, found := getFieldValue(item, p.Config.Products.Url)
		if !found {
			log.Println("failed to find product url")
			return
		}

		image, found := getFieldValue(item, p.Config.Products.Image)
		if !found || image == "" {
			image, _ = getFieldValue(item, p.Config.Products.ImageExtra)
		}

		var imageUrl string
		if image != "" {
			imageUrl = shopUrl + image
		}

		productID := p.getProductID(item)

		if productID == "" {
			log.Println("failed to find product id")
			return
		}

		title, found := getFieldValue(item, p.Config.Products.Title)
		if !found {
			log.Println("failed to find product title")
			return
		}

		title = strings.TrimSpace(title)

		priceText, found := getFieldValue(item, p.Config.Products.Price)
		if !found {
			log.Println("failed to find product price", title)
			return
		}

		productPrice, err := parsePrice(priceText)
		if err != nil {
			log.Println("failed to parsePrice price", title)
			return
		}

		log.Println("["+shop.Code+"]", title, shopUrl, imageUrl, productUrl)

		parsedProduct := models.ParsedProduct{
			ProductId: productID,
			Title:     title,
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

		if strings.TrimSpace(productID) == "" {
			return
		}

		parsedProducts = append(parsedProducts, parsedProduct)
		parsedProductsIds = append(parsedProductsIds, productID)
	})

	return parsedProducts, parsedProductsIds, nil
}

func parsePrice(value string) (int64, error) {
	value = strings.ReplaceAll(value, ".", "")

	value = strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, value)

	return strconv.ParseInt(value, 10, 64)
}
