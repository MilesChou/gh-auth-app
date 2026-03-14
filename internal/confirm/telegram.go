package confirm

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Confirmer struct {
	BotToken string
	ChatID   int64
	Timeout  time.Duration
}

type Result struct {
	Confirmed bool
	User      string
}

type sendMessageResponse struct {
	OK     bool `json:"ok"`
	Result struct {
		MessageID int `json:"message_id"`
	} `json:"result"`
}

type getUpdatesResponse struct {
	OK     bool `json:"ok"`
	Result []struct {
		UpdateID      int `json:"update_id"`
		CallbackQuery *struct {
			ID      string `json:"id"`
			Data    string `json:"data"`
			From    struct {
				Username string `json:"username"`
			} `json:"from"`
			Message struct {
				MessageID int `json:"message_id"`
			} `json:"message"`
		} `json:"callback_query"`
	} `json:"result"`
}

func (c *Confirmer) RequestConfirmation(ctx context.Context, action string, params map[string]string) (*Result, error) {
	callbackID := fmt.Sprintf("confirm_%d_%d", time.Now().UnixNano(), rand.IntN(10000))

	text := formatMessage(action, params)

	msgID, err := c.sendMessage(text, callbackID)
	if err != nil {
		return nil, fmt.Errorf("sending telegram message: %w", err)
	}

	result, err := c.pollForCallback(ctx, callbackID)
	if err != nil {
		_ = c.editMessage(msgID, text+"\n\n⏱ Timeout — 操作已取消")
		return nil, err
	}

	if result.Confirmed {
		_ = c.editMessage(msgID, text+"\n\n✅ 已確認，執行中...")
	} else {
		_ = c.editMessage(msgID, text+"\n\n❌ 已取消")
	}

	return result, nil
}

func formatMessage(action string, params map[string]string) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🔔 *操作確認請求*\n\n"))
	sb.WriteString(fmt.Sprintf("Action: `%s`\n", action))

	for k, v := range params {
		sb.WriteString(fmt.Sprintf("  %s: `%s`\n", k, v))
	}

	sb.WriteString("\n請確認是否執行此操作：")

	return sb.String()
}

func (c *Confirmer) sendMessage(text, callbackID string) (int, error) {
	keyboard := fmt.Sprintf(`{"inline_keyboard":[[{"text":"✅ Confirm","callback_data":"%s_yes"},{"text":"❌ Cancel","callback_data":"%s_no"}]]}`, callbackID, callbackID)

	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", c.BotToken)
	values := url.Values{
		"chat_id":      {fmt.Sprintf("%d", c.ChatID)},
		"text":         {text},
		"parse_mode":   {"Markdown"},
		"reply_markup": {keyboard},
	}

	resp, err := http.PostForm(apiURL, values)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var result sendMessageResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("decoding response: %w", err)
	}

	if !result.OK {
		return 0, fmt.Errorf("telegram API error")
	}

	return result.Result.MessageID, nil
}

func (c *Confirmer) pollForCallback(ctx context.Context, callbackID string) (*Result, error) {
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	offset := 0
	yesData := callbackID + "_yes"
	noData := callbackID + "_no"

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("confirmation timeout after %v", c.Timeout)
		default:
		}

		apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates?offset=%d&timeout=10&allowed_updates=[\"callback_query\"]", c.BotToken, offset)

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
		if err != nil {
			return nil, err
		}

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, fmt.Errorf("confirmation timeout after %v", c.Timeout)
			}
			continue
		}

		var updates getUpdatesResponse
		if err := json.NewDecoder(resp.Body).Decode(&updates); err != nil {
			resp.Body.Close()
			continue
		}
		resp.Body.Close()

		for _, update := range updates.Result {
			offset = update.UpdateID + 1

			if update.CallbackQuery == nil {
				continue
			}

			data := update.CallbackQuery.Data
			if data != yesData && data != noData {
				continue
			}

			_ = c.answerCallbackQuery(update.CallbackQuery.ID)

			return &Result{
				Confirmed: data == yesData,
				User:      update.CallbackQuery.From.Username,
			}, nil
		}
	}
}

func (c *Confirmer) answerCallbackQuery(queryID string) error {
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/answerCallbackQuery", c.BotToken)
	values := url.Values{
		"callback_query_id": {queryID},
	}

	resp, err := http.PostForm(apiURL, values)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

func (c *Confirmer) editMessage(messageID int, text string) error {
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/editMessageText", c.BotToken)
	values := url.Values{
		"chat_id":    {fmt.Sprintf("%d", c.ChatID)},
		"message_id": {fmt.Sprintf("%d", messageID)},
		"text":       {text},
		"parse_mode": {"Markdown"},
	}

	resp, err := http.PostForm(apiURL, values)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}
