package main

import (
	"encoding/json"

	"github.com/NICEXAI/WeWorkFinanceSDK"
)

// WeAppMessage represents an enterprise WeChat mini-program message.
//
// The SDK's WeAppMessage type predates appid and pagepath in the enterprise
// WeChat payload, so keep the complete payload here instead of dropping those
// fields during JSON unmarshalling.
type WeAppMessage struct {
	WeWorkFinanceSDK.BaseMessage
	WeApp struct {
		Title       string `json:"title,omitempty"`
		Description string `json:"description,omitempty"`
		Username    string `json:"username,omitempty"`
		DisplayName string `json:"displayname,omitempty"`
		AppID       string `json:"appid,omitempty"`
		PagePath    string `json:"pagepath,omitempty"`
	} `json:"weapp,omitempty"`
}

func decodeWeAppMessage(raw json.RawMessage) (WeAppMessage, error) {
	var message WeAppMessage
	if err := json.Unmarshal(raw, &message); err != nil {
		return WeAppMessage{}, err
	}
	return message, nil
}
