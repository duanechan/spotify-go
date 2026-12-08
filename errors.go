package spotify

import "fmt"

type APIError struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

func (a APIError) Error() string {
	return fmt.Sprintf("%d %s", a.Status, a.Message)
}

type errorResponse struct {
	Error APIError `json:"error"`
}
