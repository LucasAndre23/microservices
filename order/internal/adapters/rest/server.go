package rest

import "net/http"

type Adapter struct{}

func NewAdapter() *Adapter {
	return &Adapter{}
}

func (a *Adapter) Run(addr string) error {
	return http.ListenAndServe(addr, nil)
}
