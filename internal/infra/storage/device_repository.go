package storage

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/limon4ik-black/device-registry-service/internal/domain"
)

type DeviceRepository struct {
	pool *pgxpool.Pool
}

func NewDeviceRepository(pool *pgxpool.Pool) domain.DeviceRepository {
	return &DeviceRepository{pool: pool}
}

func (r *DeviceRepository) Save(ctx context.Context, msg *domain.DeviceMessage) error {
	if msg.ID == "" {
		msg.ID = uuid.NewString()
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO device_messages (id, mqtt, unit_guid, inventory, msg_id, text, class, level, area, address, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,NOW())`,
		msg.ID, msg.MQTT, msg.UnitGUID, msg.Inventory, msg.MsgID, msg.Text, msg.Class, msg.Level, msg.Area, msg.Address,
	)
	return err
}

func (r *DeviceRepository) FindByUnitGUID(ctx context.Context, guid string, limit, offset int) ([]domain.DeviceMessage, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM device_messages WHERE unit_guid=$1`, guid).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, mqtt, unit_guid, inventory, msg_id, text, class, level, area, address, created_at
		 FROM device_messages WHERE unit_guid=$1 ORDER BY created_at LIMIT $2 OFFSET $3`,
		guid, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var result []domain.DeviceMessage
	for rows.Next() {
		var m domain.DeviceMessage
		if err := rows.Scan(&m.ID, &m.MQTT, &m.UnitGUID, &m.Inventory, &m.MsgID, &m.Text, &m.Class, &m.Level, &m.Area, &m.Address, &m.CreatedAt); err != nil {
			return nil, 0, err
		}
		result = append(result, m)
	}
	return result, total, nil
}
