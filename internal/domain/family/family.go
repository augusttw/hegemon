package family

import "fmt"

// SuccessionWill defines estate division upon the leader's demise.
type SuccessionWill struct {
	PrimaryHeirID string  `json:"primary_heir_id"`
	TrustPct      float64 `json:"trust_pct"`
	HeirSharePct  float64 `json:"heir_share_pct"`
}

// HoldingCompany centralizes family voting power and shields assets from
// personal succession fragmentation, at the cost of collective governance.
type HoldingCompany struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	ChairPersonID      string `json:"chair_person_id"`
	VotingPolicy       string `json:"voting_policy"`
	JurisdictionID     string `json:"jurisdiction_id"`
	GovernanceCohesion int    `json:"governance_cohesion"`
	FoundedYear        int    `json:"founded_year"`
}

// FamilyBranch is a political bloc within the dynasty rather than a duplicate
// share ledger; actual ownership remains in corporate cap tables.
type FamilyBranch struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	FounderPersonID string   `json:"founder_person_id"`
	MemberIDs       []string `json:"member_ids"`
	Loyalty         int      `json:"loyalty"`
	Ambition        int      `json:"ambition"`
	VotingStance    string   `json:"voting_stance"`
}

// MarriageContract determines whether a spouse can fragment control.
type MarriageContract struct {
	PersonAID            string  `json:"person_a_id"`
	PersonBID            string  `json:"person_b_id"`
	SeparateProperty     bool    `json:"separate_property"`
	SpouseInheritancePct float64 `json:"spouse_inheritance_pct"`
	SignedYear           int     `json:"signed_year"`
}

// Family represents a persistent dynastic bloodline.
type Family struct {
	ID                string             `json:"id"`
	Surname           string             `json:"surname"`
	OriginCountryID   string             `json:"origin_country_id"`
	HeadPersonID      string             `json:"head_person_id"`
	Prestige          int                `json:"prestige"`
	TrustFundCash     int64              `json:"trust_fund_cash"`
	SlushFundCash     int64              `json:"slush_fund_cash"`
	MemberIDs         []string           `json:"member_ids"`
	FoundingYear      int                `json:"founding_year"`
	GenerationsCount  int                `json:"generations_count"`
	Will              SuccessionWill     `json:"will"`
	DynastyLore       string             `json:"dynasty_lore"`
	Holding           *HoldingCompany    `json:"holding,omitempty"`
	Branches          []FamilyBranch     `json:"branches"`
	MarriageContracts []MarriageContract `json:"marriage_contracts"`
	EstateTaxesPaid   int64              `json:"estate_taxes_paid"`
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
