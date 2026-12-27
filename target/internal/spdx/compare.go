package spdx

func CompareException(a, b string) bool { return a == b }
func CompareLicense(a, b *Expression) bool {
	if !CompareException(a.Exception, b.Exception) {
		return false
	}
	if a.License == b.License {
		return true
	}
	for _, row := range ranges {
		ia, ib := -1, -1
		for i, tier := range row {
			for _, id := range tier {
				if id == a.License {
					ia = i
				}
				if id == b.License {
					ib = i
				}
			}
		}
		if ia < 0 || ib < 0 {
			continue
		}
		if a.Plus && b.Plus {
			return true
		}
		if b.Plus && ia >= ib {
			return true
		}
		if a.Plus && ib >= ia {
			return true
		}
	}
	return false
}
