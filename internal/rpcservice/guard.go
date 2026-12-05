package rpcservice

import (
	"errors"

	"xiaotao-talk/pkg/rpcapi"
)

type Guard struct {
	Service string
	Key     []byte
	Handle  func(*rpcapi.Request, *rpcapi.Reply) error
}

func (g *Guard) Call(req *rpcapi.Request, reply *rpcapi.Reply) error {
	if !req.Verify(g.Key, g.Service) {
		return errors.New("unauthenticated RPC caller")
	}
	return g.Handle(req, reply)
}
