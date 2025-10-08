package course

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/S3ergio31/curso-go-seccion-5-domain/domain"
	"github.com/ncostamagna/go_http_client/client"
)

type Response struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
	Data    any    `json:"data"`
	Meta    any    `json:"meta"`
}

type Transport interface {
	Get(id string) (*domain.Course, error)
}

type clientHttp struct {
	client client.Transport
}

func (c *clientHttp) Get(id string) (*domain.Course, error) {
	response := Response{Data: &domain.Course{}}

	u := url.URL{}
	u.Path += fmt.Sprintf("/courses/%s", id)
	resp := c.client.Get(u.String())

	if resp.Err != nil {
		return nil, resp.Err
	}

	if err := resp.FillUp(&response); err != nil {
		return nil, fmt.Errorf("%s", resp)
	}

	if resp.StatusCode == 404 {
		return nil, ErrorNotFound{response.Message}
	}

	if resp.StatusCode > 299 {
		return nil, fmt.Errorf("%s", response.Message)
	}

	return response.Data.(*domain.Course), nil
}

func NewHttpClient(baseUrl, token string) Transport {
	header := http.Header{}

	if token != "" {
		header.Set("Authorization", token)
	}

	return &clientHttp{client.New(header, baseUrl, 5000*time.Millisecond, true)}
}
