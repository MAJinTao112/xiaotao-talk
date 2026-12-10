package rpcapi

import (
	"encoding/json"
)

const (
	UserService    = "UserService"
	ContactService = "ContactService"
	GroupService   = "GroupService"
	SessionService = "SessionService"
	MessageService = "MessageService"
	MomentService  = "MomentService"

	DispatchMethod = "Call"
)

var ServiceNames = []string{
	UserService,
	ContactService,
	GroupService,
	SessionService,
	MessageService,
	MomentService,
}

type Request struct {
	Operation string          `json:"operation"`
	Payload   json.RawMessage `json:"payload"`
	SignedAt  int64           `json:"signed_at"`
	Proof     string          `json:"proof"`
}

type Reply struct {
	Message string          `json:"message"`
	Code    int             `json:"code"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func NewRequest(operation string, payload interface{}) (*Request, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return &Request{Operation: operation, Payload: data}, nil
}

func SetReply(reply *Reply, message string, code int, data interface{}) error {
	reply.Message = message
	reply.Code = code
	if data == nil {
		reply.Data = nil
		return nil
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return err
	}
	reply.Data = encoded
	return nil
}
