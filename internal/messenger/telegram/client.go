package telegram

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Tao309/go-product-monitor/internal/httpclient"
)

type Response struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
	ErrorCode   int    `json:"error_code"`
}

type Client struct {
	Enabled     bool
	AccessToken string
	APIURL      string
	ChatID      int64
	HTTPClient  *http.Client
}

func NewClient(enabled bool, accessToken string, apiUrl string, chatId int64) *Client {
	return &Client{
		Enabled:     enabled,
		AccessToken: accessToken,
		APIURL:      apiUrl,
		ChatID:      chatId,
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (c *Client) SendMessage(message string) error {
	if message == "" {
		return fmt.Errorf("message is empty for user %d", c.ChatID)
	}

	values := url.Values{
		"chat_id": {strconv.FormatInt(c.ChatID, 10)},
		"text":    {message},
	}

	req, err := http.NewRequest(
		http.MethodPost,
		c.APIURL+c.AccessToken+"/sendMessage",
		strings.NewReader(values.Encode()),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	body, err := httpclient.DoRequest(c.HTTPClient, req)
	if err != nil {
		return err
	}

	var jsonBody Response

	if err := json.Unmarshal(body, &jsonBody); err != nil {
		return err
	}

	if !jsonBody.OK {
		return fmt.Errorf(
			"telegram error %d: %s",
			jsonBody.ErrorCode,
			jsonBody.Description,
		)
	}

	return nil
}
