package loadtest

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type Credentials struct {
	Telephone string `json:"telephone"`
	Password  string `json:"password"`
}

// Post keeps authentication in the client's cookie jar; it never logs secrets.
func Post(client *http.Client, base, path string, payload, result any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	resp, err := client.Post(strings.TrimRight(base, "/")+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var envelope struct {
		Code int             `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return err
	}
	if resp.StatusCode != 200 || envelope.Code != 200 {
		return errors.New("test login or session setup was rejected")
	}
	if result != nil {
		return json.Unmarshal(envelope.Data, result)
	}
	return nil
}

func Login(client *http.Client, base string, credentials Credentials) (string, error) {
	if credentials.Telephone == "" || credentials.Password == "" {
		return "", errors.New("supply credentials for a disposable test account")
	}
	var profile struct {
		ID string `json:"uuid"`
	}
	err := Post(client, base, "/login", credentials, &profile)
	return profile.ID, err
}
