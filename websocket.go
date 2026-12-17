package relayer

import (
	"sync"

	"github.com/fasthttp/websocket"
	"golang.org/x/time/rate"
)

type WebSocket struct {
	conn  *websocket.Conn
	mutex sync.Mutex

	// The address the connection came from, as resolved by clientIP.
	ip string

	// Protected by Server.listenersMu. Disconnect permanently forbids new listeners.
	disconnected bool
	requests     map[string]*subscriptionRequest

	// nip42; authed is written under authedMu, which is only needed to read
	// it from outside the connection's own goroutine (see authedPubkey)
	challenge string
	authed    string
	authedMu  sync.RWMutex
	limiter   *rate.Limiter

	// nip77
	negsMu sync.Mutex
	negs   map[string]*negSession
}

func (ws *WebSocket) authedPubkey() string {
	ws.authedMu.RLock()
	defer ws.authedMu.RUnlock()
	return ws.authed
}

func (ws *WebSocket) WriteJSON(any interface{}) error {
	ws.mutex.Lock()
	defer ws.mutex.Unlock()
	return ws.conn.WriteJSON(any)
}

func (ws *WebSocket) WriteMessage(t int, b []byte) error {
	ws.mutex.Lock()
	defer ws.mutex.Unlock()
	return ws.conn.WriteMessage(t, b)
}
