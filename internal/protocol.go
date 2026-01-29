package internal

type WSMessage struct {
	Event     string `json:"event"`
	AccountID string `json:"account_id"`
	Nicknames struct {
		Lasted string `json:"lasted"`
		Old    string `json:"old,omitempty"`
	} `json:"nicknames"`
}
