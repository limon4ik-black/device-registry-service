package domain

import "time"

type DeviceMessage struct {
	ID        string
	MQTT      string
	UnitGUID  string
	Inventory string
	MsgID     string
	Text      string
	Class     string
	Level     int
	Area      string
	Address   string
	CreatedAt time.Time
}
