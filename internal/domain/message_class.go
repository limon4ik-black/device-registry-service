package domain

type MessageClass string

const (
	Alarm   MessageClass = "alarm"
	Warning MessageClass = "warning"
	Info    MessageClass = "info"
	Event   MessageClass = "event"
	Command MessageClass = "command"
)
