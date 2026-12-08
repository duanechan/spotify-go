package spotify

import (
	"net/url"
	"strconv"
)

type PageOptions struct {
	Limit  int
	Offset int
}

func (p PageOptions) encode() string {
	if (p == PageOptions{}) {
		return ""
	}

	values := url.Values{}
	if p.Limit != 0 {
		values.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Offset != 0 {
		values.Set("offset", strconv.Itoa(p.Offset))
	}

	return "?" + values.Encode()
}

type Page[T any] struct {
	Href     string `json:"href"`
	Limit    int    `json:"limit"`
	Next     string `json:"next"`
	Offset   int    `json:"offset"`
	Previous string `json:"previous"`
	Total    int    `json:"total"`
	Items    []T    `json:"items"`
}
