package pmgo

import (
	"context"
	"encoding/json"
	"log"
	"net/url"

	"zikka/pmgo/internal"

	"github.com/gorilla/websocket"
)
type Client struct {
	conn *websocket.Conn

	onIgnChange    func(Player)
	onPlayerBanned func(Player)
}

func (c *Client) OnIgnChange(fn func(Player)) {
	c.onIgnChange = fn
}

func (c *Client) OnPlayerBanned(fn func(Player)) {
	c.onPlayerBanned = fn
}

func (c *Client) Connect(ctx context.Context) error {
	u := url.URL{
		Scheme: "wss",
		Host:   "api.pubg-metrics.com",
		Path:   "/ws/gateway",
	}

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return err
	}

	c.conn = conn
	go c.readLoop()
	return nil
}

func (c *Client) dispatch(msg internal.WSMessage) {
	player := Player{
		AccountID: msg.AccountID,
		Nicknames: Nicknames{
			Lasted: msg.Nicknames.Lasted,
			Old:    msg.Nicknames.Old,
		},
	}

	switch msg.Event {
	case "ignChange":
		if c.onIgnChange != nil {
			c.onIgnChange(player)
		}
	case "playerBanned":
		if c.onPlayerBanned != nil {
			c.onPlayerBanned(player)
		}
	}
}

func (c *Client) readLoop() {
	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			log.Println("read error:", err)
			return
		}

		var ws internal.WSMessage
		if err := json.Unmarshal(msg, &ws); err != nil {
			continue
		}

		c.dispatch(ws)
	}
}
