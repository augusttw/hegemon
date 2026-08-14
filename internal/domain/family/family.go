package family

import "fmt"

// SuccessionWill defines estate division upon the leader's demise.
type SuccessionWill struct {
	PrimaryHeirID string  `json:"primary_heir_id"`
	TrustPct      float64 `json:"trust_pct"`
	HeirSharePct  float64 `json:"heir_share_pct"`
}

// Family represents a persistent dynastic bloodline.
type Family struct {
	ID               string         `json:"id"`
	Surname          string         `json:"surname"`
	OriginCountryID  string         `json:"origin_country_id"`
	HeadPersonID     string         `json:"head_person_id"`
	Prestige         int            `json:"prestige"`
	TrustFundCash    int64          `json:"trust_fund_cash"`
	MemberIDs        []string       `json:"member_ids"`
	FoundingYear     int            `json:"founding_year"`
	GenerationsCount int            `json:"generations_count"`
	Will             SuccessionWill `json:"will"`
	DynastyLore      string         `json:"dynasty_lore"`
}

// AddMember adds a person to the family bloodline if not present.
func (f *Family) AddMember(personID string) {
	for _, id := range f.MemberIDs {
		if id == personID {
			return
		}
	}
	f.MemberIDs = append(f.MemberIDs, personID)
}

// RemoveMember removes a member from the active family list.
func (f *Family) RemoveMember(personID string) {
	var remaining []string
	for _, id := range f.MemberIDs {
		if id != personID {
			remaining = append(remaining, id)
		}
	}
	f.MemberIDs = remaining
}

// DepositTrustFund adds cash to the dynastic trust.
func (f *Family) DepositTrustFund(amount int64) {
	if amount > 0 {
		f.TrustFundCash += amount
		f.Prestige += int(amount / 50000000)
		if f.Prestige > 100 {
			f.Prestige = 100
		}
	}
}

// WithdrawTrustFund borrows or withdraws from the dynastic fund.
func (f *Family) WithdrawTrustFund(amount int64) error {
	if amount > f.TrustFundCash {
		return fmt.Errorf("fundo fiduciário familiar possui apenas %d em caixa", f.TrustFundCash)
	}
	f.TrustFundCash -= amount
	return nil
}
