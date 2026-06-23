package sse

type SSEMessage struct {
	EventType string
	Data      []byte
}

type Broker struct {
	clients    map[chan SSEMessage]bool
	register   chan chan SSEMessage
	unregister chan chan SSEMessage
	broadcast  chan SSEMessage
	done       chan struct{}
}

func NewBroker() *Broker {
	return &Broker{
		clients:    make(map[chan SSEMessage]bool),
		register:   make(chan chan SSEMessage),
		unregister: make(chan chan SSEMessage),
		broadcast:  make(chan SSEMessage, 64),
		done:       make(chan struct{}),
	}
}

func (b *Broker) Shutdown() { close(b.done) }

func (b *Broker) Run() {
	for {
		select {
		case ch := <-b.register:
			b.clients[ch] = true
		case ch := <-b.unregister:
			if _, ok := b.clients[ch]; ok {
				delete(b.clients, ch)
				close(ch)
			}
		case msg := <-b.broadcast:
			for ch := range b.clients {
				select {
				case ch <- msg:
				default:
				}
			}
		case <-b.done:
			return
		}
	}
}

func (b *Broker) Register(ch chan SSEMessage) {
	select {
	case b.register <- ch:
	case <-b.done:
	}
}

func (b *Broker) Unregister(ch chan SSEMessage) {
	select {
	case b.unregister <- ch:
	case <-b.done:
	}
}

func (b *Broker) Broadcast(msg SSEMessage) {
	select {
	case b.broadcast <- msg:
	default:
	}
}
