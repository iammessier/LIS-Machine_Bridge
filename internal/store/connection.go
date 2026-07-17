package store

import (
	"context"
	"fmt"
)

func (s *Store) OpenConnection(ctx context.Context, instanceID int, remoteIP string, remotePort int) (int64, error) {
	const q = `
		INSERT INTO analyzer_connections (instance_id, remote_ip, remote_port, status)
		VALUES ($1, $2, $3, 'connected')
		RETURNING connection_id`

	var id int64
	err := s.pool.QueryRow(ctx, q, instanceID, remoteIP, remotePort).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("open connection: %w", err)
	}
	return id, nil
}

func (s *Store) CloseConnection(ctx context.Context, connectionID int64, reason string) error {
	const q = `	
	UPDATE analyzer_connections
		SET disconnected_at = NOW(),
		    status = 'disconnected',
		    disconnect_reason = $2
		WHERE connection_id = $1`

	_, err := s.pool.Exec(ctx, q, connectionID, reason)
	if err != nil {
		return fmt.Errorf("close connection: %w", err)
	}
	return nil
}
