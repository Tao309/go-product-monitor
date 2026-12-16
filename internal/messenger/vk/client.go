package vk

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Tao309/go-product-monitor/internal/httpclient"
)

type Client struct {
	Enabled     bool
	AccessToken string
	APIVersion  string
	APIUrl      string
	UserId      int64
	HTTPClient  *http.Client
}

type Response struct {
	Response *int64 `json:"response"`
	Error    *struct {
		ErrorCode int    `json:"error_code"`
		ErrorMsg  string `json:"error_msg"`
	} `json:"error"`
}

func NewClient(enabled bool, accessToken string, apiVersion string, apiUrl string, userId int64) *Client {
	return &Client{
		Enabled:     enabled,
		AccessToken: accessToken,
		APIVersion:  apiVersion,
		APIUrl:      apiUrl,
		UserId:      userId,
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (c *Client) SendMessage(message string) error {
	if message == "" {
		return fmt.Errorf("message is empty for user %d", c.UserId)
	}

	values := url.Values{
		"access_token": {c.AccessToken},
		"v":            {c.APIVersion},
		"peer_id":      {strconv.FormatInt(c.UserId, 10)},
		"random_id":    {strconv.FormatInt(rand.Int64N(1_000_000_000), 10)},
		"message":      {message},
	}

	req, err := http.NewRequest(
		http.MethodPost,
		c.APIUrl+"messages.send",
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

	if jsonBody.Error != nil {
		return fmt.Errorf("vk api error %d: %s", jsonBody.Error.ErrorCode, jsonBody.Error.ErrorMsg)
	}

	if jsonBody.Response == nil {
		return fmt.Errorf("vk response is empty")
	}

	return nil
}
