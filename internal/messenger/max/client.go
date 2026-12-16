package max

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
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
	UserID      int64
	HTTPClient  *http.Client
}

func NewClient(enabled bool, accessToken string, apiUrl string, chatId int64) *Client {
	return &Client{
		Enabled:     enabled,
		AccessToken: accessToken,
		APIURL:      apiUrl,
		UserID:      chatId,
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (c *Client) SendMessage(message string) error {
	if message == "" {
		return fmt.Errorf("message is empty for user %d", c.UserID)
	}

	values := url.Values{
		"user_id": {strconv.FormatInt(c.UserID, 10)},
	}

	requestBody, err := json.Marshal(map[string]string{
		"text": message,
	})

	if err != nil {
		return err
	}

	req, err := http.NewRequest(
		http.MethodPost,
		c.APIURL+"/messages?"+values.Encode(),
		bytes.NewReader(requestBody),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", c.AccessToken)
	req.Header.Set("Content-Type", "application/json")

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
			"max error %d: %s",
			jsonBody.ErrorCode,
			jsonBody.Description,
		)
	}

	return nil
}
