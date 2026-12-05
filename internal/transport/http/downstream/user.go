package userserviceclient

import (
	"context"
	"fmt"
	"net/http"
	"time"

	apiuserservice "github.com/pre-deploy/bff-service/internal/api/downstream/userservice" // код из oapi-codegen
	"github.com/pre-deploy/bff-service/internal/domain"
	httpclient "github.com/pre-deploy/bff-service/internal/transport/http/client"
)

type Config struct {
	URL     string        `env:"URL" envDefault:"http://localhost:8880/api/v1/"`
	Timeout time.Duration `env:"TIMEOUT" envDefault:"5s"`
}

type Client struct {
	api *apiuserservice.ClientWithResponses
}

func NewClient(cfg Config) (*Client, error) {
	baseURL := cfg.URL
	httpClient := httpclient.New(cfg.Timeout * time.Second)

	api, err := apiuserservice.NewClientWithResponses(
		baseURL,
		apiuserservice.WithHTTPClient(httpClient),
	)
	if err != nil {
		return nil, fmt.Errorf("init users client: %w", err)
	}
	return &Client{api: api}, nil
}

// GetUser реализует контракт, который ожидает бизнес-логика BFF
func (c *Client) GetUser(ctx context.Context, id int64) (domain.User, error) {
	resp, err := c.api.GetUserWithResponse(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("users service request failed: %w", err)
	}

	respuser := resp.GetJSON200()

	switch resp.StatusCode() {
	case http.StatusOK:
		if resp.JSON200 == nil {
			return domain.User{}, fmt.Errorf("empty 200 response from users")
		}
		// Маппим сгенерированные указатели в чистую структуру
		return domain.User{
			ID:   respuser.Id,
			Name: respuser.Name,
		}, nil
	case http.StatusNotFound:
		return domain.User{}, domain.ErrNotFound
	default:
		return domain.User{}, fmt.Errorf("unexpected status %d from users", resp.StatusCode())
	}
}
