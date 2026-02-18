ALTER TABLE device_messages 
ADD COLUMN IF NOT EXISTS mqtt TEXT,
ADD COLUMN IF NOT EXISTS area TEXT,
ADD COLUMN IF NOT EXISTS address TEXT;

CREATE INDEX IF NOT EXISTS idx_msg_id ON device_messages(msg_id);
CREATE INDEX IF NOT EXISTS idx_class ON device_messages(class);
CREATE INDEX IF NOT EXISTS idx_mqtt ON device_messages(mqtt);
