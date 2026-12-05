package parser

import (
	"github.com/PuerkitoBio/goquery"
)

type Parser struct {
	Config StoreParserConfig
}

type Config struct {
	Stores map[string]StoreParserConfig `yaml:"stores"`
}

type StoreParserConfig struct {
	Product  ProductParserConfig  `yaml:"product"`
	Products ProductsParserConfig `yaml:"products"`
}

type ProductParserConfig struct {
	Title FieldConfig `yaml:"title"`
	Price FieldConfig `yaml:"price"`
	Image FieldConfig `yaml:"image"`
}

type ProductsParserConfig struct {
	Item       string      `yaml:"item"`
	ID         IDConfig    `yaml:"id"`
	Title      FieldConfig `yaml:"title"`
	Price      FieldConfig `yaml:"price"`
	Image      FieldConfig `yaml:"image"`
	ImageExtra FieldConfig `yaml:"image_extra"`
	Url        FieldConfig `yaml:"url"`
}

type FieldConfig struct {
	Selector  string `yaml:"selector"`
	Attribute string `yaml:"attribute"`
}

type IDConfig struct {
	Source    string `yaml:"source"`
	Selector  string `yaml:"selector"`
	Attribute string `yaml:"attribute"`
}

func New(config StoreParserConfig) *Parser {
	return &Parser{
		Config: config,
	}
}

func getFieldValue(selection *goquery.Selection, field FieldConfig) (string, bool) {
	element := selection.Find(field.Selector).First()

	if field.Attribute != "" {
		return element.Attr(field.Attribute)
	}

	return element.Text(), true
}
