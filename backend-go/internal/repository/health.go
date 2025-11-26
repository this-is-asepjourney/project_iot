# Fix missing import in repository
package repository

import (
	"context"

	"github.com/iot-monitoring/backend/internal/database"
)

// Health checks database health
func (r *Repository) Health(ctx context.Context) error {
	return r.db.Health(ctx)
}
