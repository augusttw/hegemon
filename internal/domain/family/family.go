package family

import "fmt"

// SuccessionWill dictates inheritance rules upon death or retirement.
type SuccessionWill struct {
	PrimaryHeirID   string  `json:"primary_heir_id"`
	AlternateHeirID string  `json:"alternate_heir_id,omitempty"`
	TrustPct        float64 `json:"trust_pct"`      // Percentage of personal wealth transferred to Family Trust fund
	HeirSharePct    float64 `json:"heir_share_pct"` // Percentage directly passed to appointed heir
}

// Family represents a persistent bloodline or dynastic house.
type Family struct {
	ID               string         `json:"id"`
	Surname          string         `json:"surname"`
	OriginCountryID  string         `json:"origin_country_id"`
	HeadPersonID     string         `json:"head_person_id"`
	Prestige         int            `json:"prestige"` // 0 - 100
	TrustFundCash    int64          `json:"trust_fund_cash"`
	MemberIDs        []string       `json:"member_ids"`
	FoundingYear     int            `json:"founding_year"`
	GenerationsCount int            `json:"generations_count"`
	Will             SuccessionWill `json:"will"`
	DynastyLore      string         `json:"dynasty_lore"`
}

// AddMember safely appends a member if not already present.
func (f *Family) AddMember(personID string) {
	for _, id := range f.MemberIDs {
		if id == personID {
			return
		}
	}
	f.MemberIDs = append(f.MemberIDs, personID)
}

// RemoveMember removes a deceased or disowned member.
func (f *Family) RemoveMember(personID string) {
	for i, id := range f.MemberIDs {
		if id == personID {
			f.MemberIDs = append(f.MemberIDs[:i], f.MemberIDs[i+1:]...)
			return
		}
	}
}

// Description returns a summary of the family status.
func (f Family) Description() string {
	return fmt.Sprintf("House of %s (Prestige: %d, Trust Fund: $%dM, Members: %d)",
		f.Surname, f.Prestige, f.TrustFundCash/1000000, len(f.MemberIDs))
}
