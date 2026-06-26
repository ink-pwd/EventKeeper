package sender

type Sender interface {
	Send(msg []byte) error
}
