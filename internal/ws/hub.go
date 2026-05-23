package ws

import (
	"encoding/json"
)

// MessageType 消息类型，与前端约定
type MessageType int

const (
	TypeNewOrder MessageType = 1 // 新订单提醒
	TypeRemind   MessageType = 2 // 催单提醒
)

// Message 发送给前端的 WebSocket 消息
type Message struct {
	Type    MessageType `json:"type"`
	OrderID int64       `json:"orderId"`
}

// Hub 管理所有 WebSocket 客户端连接
type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan Message, 256),
	}
}

// Run 启动 hub 的事件循环，在一个独立 goroutine 中运行
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.Close()
			}

		case msg := <-h.broadcast:
			data, err := json.Marshal(msg)
			if err != nil {
				continue
			}
			for client := range h.clients {
				select {
				case client.Send() <- data:
				default:
					// 发送缓冲区满，关闭 send 通道让 WritePump 自行退出
					close(client.Send())
					delete(h.clients, client)
				}
			}
		}
	}
}

// Register 返回注册通道
func (h *Hub) Register() chan<- *Client {
	return h.register
}

// Unregister 返回注销通道
func (h *Hub) Unregister() chan<- *Client {
	return h.unregister
}

// BroadcastNewOrder 广播新订单提醒
func (h *Hub) BroadcastNewOrder(orderID int64) {
	h.broadcast <- Message{Type: TypeNewOrder, OrderID: orderID}
}

// BroadcastRemind 广播催单提醒
func (h *Hub) BroadcastRemind(orderID int64) {
	h.broadcast <- Message{Type: TypeRemind, OrderID: orderID}
}
