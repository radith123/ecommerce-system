package infra

import (
    "context"
    "errors"
    "net/http"
    "time"
)

type PaymentClient struct {
    baseURL string
    client  *http.Client
}

func NewPaymentClient(url string) *PaymentClient {
    return &PaymentClient{
        baseURL: url,
        client: &http.Client{
            Timeout: 3 * time.Second,
        },
    }
}

func (c *PaymentClient) Pay(ctx context.Context) error {
    req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/pay", nil)
    if err != nil {
        return err
    }

    resp, err := c.client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode != 200 {
        return errors.New("payment failed")
    }

    return nil
}