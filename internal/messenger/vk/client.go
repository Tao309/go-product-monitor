package vk

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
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

func NewClient(groupID int, accessToken string, apiVersion string, apiUrl string, userId int64) *Client {
	return &Client{
		AccessToken: accessToken,
		APIVersion:  apiVersion,
		APIUrl:      apiUrl,
		UserId:      userId,
		HTTPClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *Client) SendMessage(message string) error {
	if message == "" {
		return fmt.Errorf("message is empty for user %d", c.UserId)
	}

	sendUrl := c.APIUrl + "messages.send"

	values := url.Values{
		"access_token": {c.AccessToken},
		"v":            {c.APIVersion},
		"peer_id":      {strconv.FormatInt(c.UserId, 10)},
		"random_id":    {strconv.FormatInt(rand.Int64N(1_000_000_000), 10)},
		"message":      {message},
	}

	resp, err := c.HTTPClient.Post(
		sendUrl,
		"application/x-www-form-urlencoded",
		strings.NewReader(values.Encode()),
	)

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected HTTP status: %s => %s", resp.Status, sendUrl)
	}

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return fmt.Errorf("failed to read VK response: %w", err)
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
