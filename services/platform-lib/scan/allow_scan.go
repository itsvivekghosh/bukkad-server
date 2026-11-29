package scan

// AllowFullScan is a marker type used to indicate that a repository method
// permits full table scans. This is the Go equivalent of the Java
// @AllowFullScan annotation.
type AllowFullScan struct{}

// NewAllowFullScan creates a new AllowFullScan marker.
func NewAllowFullScan() *AllowFullScan {
	return &AllowFullScan{}
}
