package pmgo

type Nicknames struct {
	Lasted string `json:"lasted"`
	Old    string `json:"old,omitempty"`
}

type Player struct {
	AccountID string    `json:"account_id"`
	Nicknames Nicknames `json:"nicknames"`
}
