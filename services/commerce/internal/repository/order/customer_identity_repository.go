package order

import (
	"context"
	"strconv"
	"strings"
)

// ResolveLegacyCustomerID maps an authenticated identity (JWT `sub`) to the
// legacy BIGINT customer id used by commerce orders/carts:
//   - numeric subs pass through unchanged (legacy Java tokens);
//   - UUID subs are looked up in customer_identity_map and allocated a new
//     legacy id on first sight (stable thereafter, race-safe via
//     ON CONFLICT DO NOTHING + select).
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

	var id int64
	err := r.db.QueryRow(ctx,
		`INSERT INTO customer_identity_map (identity_user_id, legacy_customer_id)
		 VALUES ($1, nextval('customer_identity_seq'))
		 ON CONFLICT (identity_user_id) DO NOTHING
		 RETURNING legacy_customer_id`, sub).Scan(&id)
	if err == nil {
		return id, nil
	}
	// Conflict (or no row returned): read the existing mapping.
	err = r.db.QueryRow(ctx,
		`SELECT legacy_customer_id FROM customer_identity_map WHERE identity_user_id = $1`, sub).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}
