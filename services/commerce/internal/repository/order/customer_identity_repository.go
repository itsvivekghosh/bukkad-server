package order

import (
	"context"
	"strconv"
	"strings"
)

// ResolveLegacyCustomerID maps an authenticated identity (JWT `sub`) to the
// legacy BIGINT customer id commerce data is keyed by:
//   - numeric subs pass through unchanged (legacy Java tokens);
//   - UUID subs are looked up in users table by id_uuid to get the BIGINT id.
func (r *Repository) ResolveLegacyCustomerID(ctx context.Context, sub string) (int64, error) {
	sub = strings.TrimSpace(sub)
	if sub == "" {
		return 0, nil
	}
	if n, err := strconv.ParseInt(sub, 10, 64); err == nil && n > 0 {
		return n, nil
	}
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	// Look up the user's BIGINT id by id_uuid
	var id int64
	err := r.db.QueryRow(ctx,
		`SELECT id FROM users WHERE id_uuid = $1`, sub).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}
