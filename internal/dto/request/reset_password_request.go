package request

type ResetPasswordRequest struct {
	Telephone string `json:"telephone"`
	SmsCode   string `json:"sms_code"`
	Password  string `json:"password"`
}
