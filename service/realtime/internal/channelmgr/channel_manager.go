// Package channelmgr 将在线用户映射到 WebSocket 连接。
package channelmgr

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const writeTimeout = 10 * time.Second

// Client 用一个写锁包装连接，因为 gorilla/websocket 不允许并发写入。
type Client struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

// Write 发送一个文本帧，可安全地被并发调用。
func (c *Client) Write(payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	return c.conn.WriteMessage(websocket.TextMessage, payload)
}

// Conn 返回底层的连接。
func (c *Client) Conn() *websocket.Conn {
	return c.conn
}

// Manager 持有用户与连接之间的映射表。
type Manager struct {
	mu     sync.RWMutex
	byUser map[string]*Client
	byConn map[*websocket.Conn]string
}

// New 创建一个空 Manager。
func New() *Manager {
	return &Manager{
		byUser: make(map[string]*Client),
		byConn: make(map[*websocket.Conn]string),
	}
}

// Add 将用户绑定到一个连接，并关闭该用户之前的连接。
func (m *Manager) Add(userID string, conn *websocket.Conn) *Client {
	m.mu.Lock()
	defer m.mu.Unlock()

	if old, ok := m.byUser[userID]; ok {
		delete(m.byConn, old.conn)
		_ = old.conn.Close()
	}

	client := &Client{conn: conn}
	m.byUser[userID] = client
	m.byConn[conn] = userID
	return client
}

// Get 返回指定用户的客户端；若该用户在本节点处于离线状态，则返回 nil。
func (m *Manager) Get(userID string) *Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.byUser[userID]
}

// RemoveByConn 移除一个连接，并返回该连接对应的用户 ID。
func (m *Manager) RemoveByConn(conn *websocket.Conn) string {
	m.mu.Lock()
	defer m.mu.Unlock()

	userID, ok := m.byConn[conn]
	if !ok {
		return ""
	}
	delete(m.byConn, conn)
	delete(m.byUser, userID)
	return userID
}

// RemoveByUser 关闭并移除指定用户的连接。
func (m *Manager) RemoveByUser(userID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	client, ok := m.byUser[userID]
	if !ok {
		return
	}
	delete(m.byUser, userID)
	delete(m.byConn, client.conn)
}

// OnlineCount 返回本节点上的在线用户数。
func (m *Manager) OnlineCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.byUser)
}

// Send 向指定用户写入数据。当用户离线或写入失败时返回 false。
func (m *Manager) Send(userID string, payload []byte) bool {
	client := m.Get(userID)
	if client == nil {
		return false
	}
	return client.Write(payload) == nil
}
