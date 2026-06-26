package coupon

// GetAllowedProductTypes maps a coupon type to its valid product types for order use.
// Returns nil for "electricity" (cannot be used in orders).
func GetAllowedProductTypes(couponType string) []string {
	switch couponType {
	case "computing":
		return []string{"hosted", "rental_package", "rental_daily"}
	case "service":
		return []string{"direct"}
	case "general":
		return []string{"hosted", "direct", "rental_package", "rental_daily"}
	default:
		return nil
	}
}
