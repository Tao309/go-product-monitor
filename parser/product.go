package parser

import "github.com/Tao309/go-product-monitor/models"

func (p *Parser) ParseProduct(html []byte) (*models.ParsedProduct, error) {
	// Создание goquery.Document
	// Получение title, price, image
	// Возврат одного Product

	var product models.ParsedProduct



	return &product, nil
}
