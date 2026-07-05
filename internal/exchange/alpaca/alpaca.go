package alpaca

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/BitBanknz/bitbank-alpaca-bot/internal/config"
	"github.com/BitBanknz/bitbank-alpaca-bot/internal/exchange"
)

type Client struct {
	cfg  config.Config
	http *http.Client
}

func NewClient(cfg config.Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: 15 * time.Second}}
}

func (c *Client) PlaceMarketOrder(ctx context.Context, order exchange.OrderIntent) (exchange.OrderResult, error) {
	if !c.cfg.LiveEnabled() {
		raw, _ := json.Marshal(order)
		return exchange.OrderResult{ClientOrderID: order.ClientOrderID, Raw: string(raw), DryRun: true}, nil
	}
	if c.cfg.ExchangeAPIKey == "" || c.cfg.ExchangeAPISecret == "" {
		return exchange.OrderResult{}, fmt.Errorf("missing Alpaca credentials")
	}
	body := map[string]string{
		"symbol":          alpacaSymbol(order.Pair),
		"side":            strings.ToLower(order.Side),
		"type":            "market",
		"time_in_force":   "day",
		"client_order_id": safeClientOrderID(order.ClientOrderID, 48),
	}
	if strings.EqualFold(order.Side, "BUY") {
		body["notional"] = formatAmount(order.QuoteAmount)
	} else {
		body["qty"] = formatAmount(order.BaseAmount)
	}
	rawBody, err := json.Marshal(body)
	if err != nil {
		return exchange.OrderResult{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.ExchangeBaseURL+"/v2/orders", bytes.NewReader(rawBody))
	if err != nil {
		return exchange.OrderResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("APCA-API-KEY-ID", c.cfg.ExchangeAPIKey)
	req.Header.Set("APCA-API-SECRET-KEY", c.cfg.ExchangeAPISecret)
	resp, err := c.http.Do(req)
	if err != nil {
		return exchange.OrderResult{}, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return exchange.OrderResult{}, fmt.Errorf("alpaca status=%d body=%s", resp.StatusCode, string(respBody))
	}
	var parsed struct {
		ID            string `json:"id"`
		ClientOrderID string `json:"client_order_id"`
	}
	_ = json.Unmarshal(respBody, &parsed)
	return exchange.OrderResult{ID: parsed.ID, ClientOrderID: firstNonEmpty(parsed.ClientOrderID, order.ClientOrderID), Raw: string(respBody)}, nil
}

func alpacaSymbol(pair string) string {
	pair = strings.ToUpper(strings.TrimSpace(pair))
	pair = strings.ReplaceAll(pair, "_", "/")
	pair = strings.ReplaceAll(pair, "-", "/")
	if !strings.Contains(pair, "/") && strings.HasSuffix(pair, "USDT") && len(pair) > 4 {
		return strings.TrimSuffix(pair, "USDT") + "/USDT"
	}
	return pair
}

func formatAmount(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func safeClientOrderID(raw string, max int) string {
	clean := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			return r
		}
		return -1
	}, raw)
	if len(clean) > max {
		return clean[:max]
	}
	return clean
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
