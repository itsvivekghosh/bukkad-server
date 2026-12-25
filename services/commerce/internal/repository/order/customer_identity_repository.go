package order

import (
	"context"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// ResolveLegacyCustomerID maps an authenticated identity (JWT `sub`) to the
// legacy BIGINT customer id commerce data is keyed by:
//   - numeric subs pass through unchanged (legacy Java tokens);
//   - UUID subs are converted to a stable BIGINT (same encoding the cart
//     handler uses), keeping customer identity consistent across carts and
//     orders without requiring a separate users-table BIGINT id column.
func (r *Repository) ResolveLegacyCustomerID(ctx context.Context, sub string) (int64, error) {
	sub = strings.TrimSpace(sub)
	if sub == "" {
		return 0, nil
	}
	if n, err := strconv.ParseInt(sub, 10, 64); err == nil && n > 0 {
		return n, nil
	}
	if parsed, err := uuid.Parse(sub); err == nil {
		return int64(binary.BigEndian.Uint64(parsed[:8])), nil
	}
	return 0, fmt.Errorf("unable to resolve customer id from subject %q", sub)
}
