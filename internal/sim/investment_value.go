package sim

import "hegemon/internal/domain"

// RefreshCorporateInvestmentValues marks-to-market every corporate equity
// stake. The parent's book value then includes its holdings, so buying shares
// with corporate cash increases the parent's fundamental value instead of
// simply making cash disappear.
func RefreshCorporateInvestmentValues(w *domain.World) {
	for _, corp := range w.Corporations {
		if corp == nil {
			continue
		}
		total := int64(0)
		for id, target := range w.Corporations {
			if target == nil || id == corp.ID || target.TotalShares <= 0 {
				continue
			}
			shares := target.CapTable[corp.ID]
			if shares > 0 {
				total += int64(float64(shares) * target.SharePrice)
			}
		}
		corp.InvestmentValue = total
	}
}
