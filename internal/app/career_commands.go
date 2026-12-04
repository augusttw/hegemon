package app

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/justice"
	"hegemon/internal/domain/person"
	"hegemon/internal/domain/politics"
	"hegemon/internal/sim"
)

// boardSupport returns the average approval of independent directors. A
// wholly owned company with no independent board is treated as fully aligned.
func boardSupport(corp *corporation.Corporation) float64 {
	if corp == nil || len(corp.Board) == 0 {
		return 100
	}
	total, count := 0, 0
	for _, member := range corp.Board {
		if member.IsPlayer {
			continue
		}
		total += member.Approval
		count++
	}
	if count == 0 {
		return 100
	}
	return float64(total) / float64(count)
}

// beneficialPlayerOwnership measures the player's economic stake, including
// the family vehicle and the primary company the player controls.
// PlayerOwnership exposes the beneficial stake calculation to the TUI.
func (app *App) PlayerOwnership(target *corporation.Corporation) float64 {
	return beneficialPlayerOwnership(app, target)
}

func beneficialPlayerOwnership(app *App, target *corporation.Corporation) float64 {
	if app.World == nil || target == nil || target.TotalShares <= 0 {
		return 0
	}
	ids := map[string]bool{}
	if player := app.World.GetPlayer(); player != nil {
		ids[player.ID] = true
	}
	if fam := app.World.GetPlayerFamily(); fam != nil {
		ids[fam.ID] = true
	}
	if primary := app.World.GetPlayerCorp(); primary != nil && primary.ID != target.ID {
		ids[primary.ID] = true
	}
	owned := int64(0)
	for id := range ids {
		owned += target.CapTable[id]
	}
	return float64(owned) / float64(target.TotalShares) * 100.0
}

// DivertCorporateFundsCommand moves operating cash into the dynasty. The
// disclosed route requires board support and creates a paper trail; the covert
// route builds a hidden slush fund and forensic exposure.
type DivertCorporateFundsCommand struct {
	Amount    int64
	Disclosed bool
}

func (c DivertCorporateFundsCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	player := app.World.GetPlayer()
	fam := app.World.GetPlayerFamily()
	if corp == nil || player == nil || fam == nil {
		return fmt.Errorf("corporação ou dinastia indisponível")
	}
	if corp.CEO_ID != player.ID {
		return fmt.Errorf("apenas o CEO em exercício pode ordenar a transferência")
	}
	if c.Amount < 1_000_000 {
		return fmt.Errorf("valor mínimo de transferência é $1M")
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("caixa corporativo insuficiente")
	}
	if c.Disclosed {
		required := 50.0
		if c.Amount > corp.Cash/4 {
			required = 60.0
		}
		if support := boardSupport(corp); support < required {
			return fmt.Errorf("o conselho rejeitou a transação com parte relacionada (apoio %.0f%%, exigido %.0f%%)", support, required)
		}
		corp.Cash -= c.Amount
		fam.TrustFundCash += c.Amount
		riskGain := int(math.Max(1, math.Min(10, float64(c.Amount)/math.Max(float64(corp.TrailingAnnualRevenue)/20, 1))))
		app.World.RelatedPartyRisk = minCommandInt(100, app.World.RelatedPartyRisk+riskGain)
		for i := range corp.Board {
			corp.Board[i].Approval = maxIntCommand(0, corp.Board[i].Approval-2)
		}
		app.World.Archive.AddNews(app.Calendar.String(), "Governança",
			fmt.Sprintf("%s Aprova Transação com Parte Relacionada", corp.Name),
			fmt.Sprintf("O conselho autorizou a transferência de %s para o veículo familiar, com parecer jurídico e divulgação ao mercado.", formatMoney(c.Amount)),
			"Corporate Governance Review")
		app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
			"Transação com Parte Relacionada", fmt.Sprintf("%s transferidos da companhia para o fundo fiduciário da família, com aprovação do conselho.", formatMoney(c.Amount)), "Governança")
		return nil
	}

	corp.Cash -= c.Amount
	fam.SlushFundCash += c.Amount
	app.World.EmbezzledTotal += c.Amount
	riskGain := 2 + int(float64(c.Amount)/math.Max(float64(corp.TrailingAnnualRevenue), 1)*30)
	riskGain = int(math.Max(1, math.Min(25, float64(riskGain))))
	app.World.RelatedPartyRisk = minCommandInt(100, app.World.RelatedPartyRisk+riskGain)
	player.Secrets = append(player.Secrets, fmt.Sprintf("Desviou %s do caixa de %s para um fundo não declarado.", formatMoney(c.Amount), corp.Name))
	if len(player.Secrets) > 20 {
		player.Secrets = player.Secrets[len(player.Secrets)-20:]
	}
	return nil
}

// LaunderSlushFundCommand converts hidden cash into personal wealth at a
// laundering cost. It leaves no corporate record, but feeds audit exposure.
type LaunderSlushFundCommand struct {
	Amount int64
}

func (c LaunderSlushFundCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	player := app.World.GetPlayer()
	if fam == nil || player == nil {
		return fmt.Errorf("dinastia indisponível")
	}
	if c.Amount < 1_000_000 || fam.SlushFundCash < c.Amount {
		return fmt.Errorf("caixa dois insuficiente (disponível: %s)", formatMoney(fam.SlushFundCash))
	}
	fam.SlushFundCash -= c.Amount
	net := c.Amount * 80 / 100
	player.Wealth += net
	app.World.RelatedPartyRisk = minCommandInt(100, app.World.RelatedPartyRisk+3+int(c.Amount/20_000_000))
	player.Secrets = append(player.Secrets, fmt.Sprintf("Lavou %s de caixa dois para patrimônio pessoal.", formatMoney(c.Amount)))
	if len(player.Secrets) > 20 {
		player.Secrets = player.Secrets[len(player.Secrets)-20:]
	}
	return nil
}

// BribeBoardMemberCommand buys loyalty with slush-fund cash instead of
// corporate money, leaving the official minutes untouched.
type BribeBoardMemberCommand struct {
	DirectorIndex int
	Amount        int64
}

func (c BribeBoardMemberCommand) Execute(app *App) error {
	if app.World.IsPlayerJailed() {
		return fmt.Errorf("você está preso e perdeu acesso ao conselho")
	}
	fam := app.World.GetPlayerFamily()
	corp := app.World.GetPlayerCorp()
	if fam == nil || corp == nil {
		return fmt.Errorf("estrutura societária indisponível")
	}
	if c.Amount < 1_000_000 || fam.SlushFundCash < c.Amount {
		return fmt.Errorf("caixa dois insuficiente")
	}
	if c.DirectorIndex < 0 || c.DirectorIndex >= len(corp.Board) {
		return fmt.Errorf("conselheiro inválido")
	}
	member := &corp.Board[c.DirectorIndex]
	if member.IsPlayer {
		return fmt.Errorf("não é possível subornar o próprio assento")
	}
	fam.SlushFundCash -= c.Amount
	member.Loyalty = minCommandInt(100, member.Loyalty+25)
	member.Approval = minCommandInt(100, member.Approval+15)
	member.LastVoteRationale = "Apoio reforçado após consultoria privada."
	app.World.RelatedPartyRisk = minCommandInt(100, app.World.RelatedPartyRisk+3)
	return nil
}

// SignIntercompanyContractCommand creates a real weekly cash flow between two
// companies. If both are under player influence, it is a related-party
// transaction and can be disclosed or kept off the minutes.
type SignIntercompanyContractCommand struct {
	BuyerCorpID  string
	SellerCorpID string
	Service      corporation.ServiceType
	WeeklyAmount int64
	Weeks        int
	Disclosed    bool
}

func (c SignIntercompanyContractCommand) Execute(app *App) error {
	if app.World.IsPlayerJailed() {
		return fmt.Errorf("você está preso e não pode assinar contratos corporativos")
	}
	player := app.World.GetPlayer()
	buyer := app.World.GetPlayerCorp()
	if c.BuyerCorpID != "" {
		buyer = app.World.Corporations[c.BuyerCorpID]
	}
	seller := app.World.Corporations[c.SellerCorpID]
	if buyer == nil || player == nil || seller == nil || seller.IsBankrupt {
		return fmt.Errorf("comprador ou fornecedor indisponível")
	}
	if seller.ID == buyer.ID {
		return fmt.Errorf("a empresa não pode contratar a si mesma")
	}
	buyerControl := beneficialPlayerOwnership(app, buyer)
	if buyer.CEO_ID != player.ID && buyerControl < 50.0 {
		return fmt.Errorf("apenas o CEO ou um controlador com 50%%+ pode assinar pela compradora")
	}
	if buyer.CEO_ID != player.ID && !c.Disclosed {
		return fmt.Errorf("um controlador que não é CEO só pode assinar contratos divulgados ao conselho")
	}
	if buyer.CEO_ID != player.ID {
		if support := boardSupport(buyer); support < 50 {
			return fmt.Errorf("o conselho da compradora rejeitou o contrato (apoio %.0f%%)", support)
		}
	}
	if !corporation.SellerCanDeliver(seller, c.Service) {
		return fmt.Errorf("%s não tem a divisão necessária para entregar %s", seller.Name, c.Service)
	}
	if c.WeeklyAmount < 250_000 {
		return fmt.Errorf("valor semanal mínimo é $250K")
	}
	weeks := c.Weeks
	if weeks <= 0 {
		weeks = 13
	}
	if weeks > 104 {
		weeks = 104
	}
	if buyer.Cash < c.WeeklyAmount*2 {
		return fmt.Errorf("a compradora precisa de pelo menos duas semanas de caixa para garantir o contrato")
	}
	fair := corporation.FairWeeklyServiceRate(c.Service, buyer)
	overprice := 0.0
	if fair > 0 {
		overprice = float64(c.WeeklyAmount)/float64(fair) - 1
	}
	related := beneficialPlayerOwnership(app, seller) >= 25.0
	if related && c.Disclosed {
		if support := boardSupport(buyer); support < 50 {
			return fmt.Errorf("o conselho da compradora rejeitou o contrato com parte relacionada (apoio %.0f%%)", support)
		}
	}
	if related && !c.Disclosed && buyer.CEO_ID != player.ID {
		return fmt.Errorf("contratos sigilosos exigem que você seja o CEO da compradora")
	}

	contract := corporation.IntercompanyContract{
		ID:             fmt.Sprintf("interco_%d_%s", app.Calendar.TotalWeeks, seller.ID),
		BuyerCorpID:    buyer.ID,
		SellerCorpID:   seller.ID,
		Service:        c.Service,
		WeeklyAmount:   c.WeeklyAmount,
		TotalWeeks:     weeks,
		RemainingWeeks: weeks,
		Disclosed:      c.Disclosed,
		RelatedParty:   related,
		OverpricePct:   overprice,
		StartedWeek:    int(app.Calendar.TotalWeeks),
		CreatedBy:      player.ID,
	}
	app.World.IntercompanyContracts = append(app.World.IntercompanyContracts, contract)
	if len(app.World.IntercompanyContracts) > 40 {
		app.World.IntercompanyContracts = app.World.IntercompanyContracts[len(app.World.IntercompanyContracts)-40:]
	}
	if related && !c.Disclosed {
		app.World.RelatedPartyRisk = minCommandInt(100, app.World.RelatedPartyRisk+2+int(math.Max(0, overprice)))
	}
	if c.Disclosed {
		app.World.Archive.AddNews(app.Calendar.String(), "Contratos",
			fmt.Sprintf("%s Contrata %s da %s", buyer.Name, c.Service, seller.Name),
			fmt.Sprintf("Contrato de %s por semana durante %d semanas, aprovado pelo conselho e divulgado ao mercado.", formatMoney(c.WeeklyAmount), weeks),
			"Corporate Wire")
		app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
			"Contrato Intercompany", fmt.Sprintf("%s contratou %s de %s por %d semanas.", buyer.Name, c.Service, seller.Name, weeks), "Corporativo")
	}
	return nil
}

// ResignAsCEOCommand leaves the executive seat while retaining ownership.
type ResignAsCEOCommand struct{}

func (c ResignAsCEOCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	player := app.World.GetPlayer()
	if corp == nil || player == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if corp.CEO_ID != player.ID {
		return fmt.Errorf("você não é o CEO em exercício de %s", corp.Name)
	}
	successor := sim.VacateCEOSpot(app.World, &app.Calendar, corp.ID, "renúncia voluntária")
	if successor == nil {
		return fmt.Errorf("o conselho não encontrou um substituto; a renúncia não foi aceita")
	}
	return nil
}

// AssumeCEOCommand appoints the player as CEO of another company, either by
// majority control or through a board vote funded as a proxy campaign.
type AssumeCEOCommand struct {
	TargetCorpID string
}

func (c AssumeCEOCommand) Execute(app *App) error {
	if app.World.IsPlayerJailed() {
		return fmt.Errorf("você está preso e não pode assumir cargo executivo")
	}
	player := app.World.GetPlayer()
	target := app.World.Corporations[c.TargetCorpID]
	if player == nil || target == nil || target.IsBankrupt {
		return fmt.Errorf("empresa-alvo indisponível")
	}
	if target.CEO_ID == player.ID {
		return fmt.Errorf("você já é o CEO de %s", target.Name)
	}
	if current := app.World.GetPlayerCorp(); current != nil && current.CEO_ID == player.ID {
		return fmt.Errorf("renuncie ao cargo de CEO atual antes de assumir outra empresa")
	}

	ownership := beneficialPlayerOwnership(app, target)
	if ownership < 50.0 {
		if ownership < 10.0 && player.Attributes.Network < 70 {
			return fmt.Errorf("você precisa de 10%% do capital ou de uma rede executiva forte (Network 70+)")
		}
		cost := int64(3_000_000)
		if player.Wealth < cost {
			return fmt.Errorf("a campanha de procuração exige $3M de patrimônio pessoal")
		}
		prop := corporation.BoardProposal{
			ID:              fmt.Sprintf("prop_ceo_%d", app.Calendar.TotalWeeks),
			Type:            corporation.ProposalReplaceExecutive,
			Title:           fmt.Sprintf("Nomeação de %s como CEO", player.FullName()),
			Description:     fmt.Sprintf("Substituir %s no comando executivo de %s.", target.CEO_ID, target.Name),
			Cost:            cost,
			TargetID:        target.CEO_ID,
			TargetName:      target.Name,
			ExpectedBenefit: "Nova liderança alinhada à visão do acionista proponente.",
		}
		target.EvaluateBoardProposal(&prop)
		if !prop.Passed {
			player.Wealth -= cost
			return fmt.Errorf("o conselho rejeitou a nomeação (%.1f%% a favor); a campanha custou $3M", prop.TotalWeightFor)
		}
		player.Wealth -= cost
	}

	salary := int64(500_000)
	if previous := app.World.People[target.CEO_ID]; previous != nil && previous.Salary > salary {
		salary = previous.Salary
	}
	if err := sim.InstallPlayerAsCEO(app.World, &app.Calendar, target.ID, salary, "nomeação aprovada pelo conselho"); err != nil {
		return err
	}
	return nil
}

// FoundNewCompanyCommand creates a new private company from the player's
// personal wealth. The player must not already run another company.
type FoundNewCompanyCommand struct {
	Name      string
	SectorID  string
	CountryID string
	Capital   int64
}

func (c FoundNewCompanyCommand) Execute(app *App) error {
	if app.World.IsPlayerJailed() {
		return fmt.Errorf("você está preso e não pode fundar empresa")
	}
	player := app.World.GetPlayer()
	if player == nil {
		return fmt.Errorf("protagonista indisponível")
	}
	if current := app.World.GetPlayerCorp(); current != nil && current.CEO_ID == player.ID {
		return fmt.Errorf("renuncie ao cargo de CEO atual antes de fundar uma nova empresa")
	}
	capital := c.Capital
	if capital <= 0 {
		capital = 25_000_000
	}
	if capital < 10_000_000 {
		return fmt.Errorf("capital mínimo para fundar uma empresa é $10M")
	}
	setupFee := int64(2_000_000)
	if player.Wealth < capital+setupFee {
		return fmt.Errorf("patrimônio pessoal insuficiente: exige %s", formatMoney(capital+setupFee))
	}
	countryID := c.CountryID
	if countryID == "" {
		countryID = player.CountryID
	}
	if app.World.Countries[countryID] == nil {
		return fmt.Errorf("país inválido")
	}
	sectorID := c.SectorID
	if sectorID == "" {
		sectorID = chooseFounderSector(player)
	}
	if app.Content != nil {
		valid := false
		for _, sector := range app.Content.Sectors {
			if sector.ID == sectorID {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("setor inválido: %s", sectorID)
		}
	}
	name := strings.TrimSpace(c.Name)
	if name == "" {
		name = player.LastName + " Ventures"
	}

	corpID := fmt.Sprintf("corp_founded_%d", app.Calendar.TotalWeeks)
	totalShares := int64(1_000_000)
	newCorp := &corporation.Corporation{
		ID:                      corpID,
		Name:                    name,
		Ticker:                  founderTicker(name),
		CountryID:               countryID,
		CEO_ID:                  player.ID,
		Valuation:               capital,
		Cash:                    capital,
		FundamentalValue:        capital,
		TotalShares:             totalShares,
		SharePrice:              float64(capital) / float64(totalShares),
		CapTable:                map[string]int64{player.ID: totalShares},
		IsPubliclyTraded:        false,
		PublicTrust:             55,
		GovAccess:               10,
		BrandRating:             40,
		TechRating:              50,
		SecurityRating:          40,
		CounterIntelRating:      40,
		Personality:             "PlayerControlled",
		Description:             "Empresa fundada pelo protagonista com capital pessoal.",
		DividendPayoutPct:       0,
		MarketSentiment:         50,
		ExpectedQuarterlyIncome: capital / 40,
	}
	newCorp.Divisions = []corporation.Division{founderDivision(corpID, sectorID, countryID, capital)}
	newCorp.Board = []corporation.BoardMember{
		{
			PersonID: player.ID, SeatTitle: "Fundador & CEO", SharesOwned: totalShares,
			Loyalty: 100, Approval: 100, IsPlayer: true, Preference: corporation.DirectorPrefGrowth,
			Personality: "Founder", RepresentingID: player.ID,
		},
	}
	for i := 0; i < 2; i++ {
		director := app.newIndependentDirector(countryID, corpID, i)
		if director != nil {
			pref := corporation.DirectorPrefGrowth
			if i == 1 {
				pref = corporation.DirectorPrefConservative
			}
			newCorp.Board = append(newCorp.Board, corporation.BoardMember{
				PersonID: director.ID, SeatTitle: "Conselheiro Independente", SharesOwned: 0,
				Loyalty: 55, Approval: 60, Preference: pref, Personality: "Independent",
			})
		}
	}

	app.World.Corporations[corpID] = newCorp
	app.World.PlayerCorpID = corpID
	player.EmployerCorpID = corpID
	player.Role = person.RoleCEO
	player.PositionTitle = "Fundador & CEO"
	player.Salary = 500_000
	player.Wealth -= capital + setupFee
	_ = app.World.GetPlayerIntel()
	sim.RefreshMarketShares(app.World)
	newCorp.RecalculateValuation()

	app.World.Archive.AddNews(app.Calendar.String(), "Empresas",
		fmt.Sprintf("Nova Companhia: %s Inicia Operações", name),
		fmt.Sprintf("Fundada com %s de capital pessoal no setor de %s.", formatMoney(capital), sectorID), "Venture Daily")
	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Fundação de Nova Empresa", fmt.Sprintf("%s fundou %s com %s de capital próprio.", player.FullName(), name, formatMoney(capital)), "Carreira")
	return nil
}

func chooseFounderSector(player *person.Person) string {
	attributes := []struct {
		value  int
		sector string
	}{
		{player.Attributes.Technology, "ai"},
		{player.Attributes.Finance, "finance"},
		{player.Attributes.Creativity, "media"},
		{player.Attributes.Network, "logistics"},
		{player.Attributes.Politics, "defense"},
		{player.Attributes.Leadership, "energy"},
	}
	best := attributes[0]
	for _, candidate := range attributes[1:] {
		if candidate.value > best.value {
			best = candidate
		}
	}
	return best.sector
}

func founderDivision(corpID, sectorID, countryID string, capital int64) corporation.Division {
	capacity := capital * 3 / 2
	return corporation.Division{
		ID:                fmt.Sprintf("div_founded_%s", corpID),
		CorpID:            corpID,
		Name:              "Operação Fundadora",
		SectorID:          sectorID,
		CountryID:         countryID,
		AnnualCapacity:    capacity,
		TrailingRevenue:   capital * 4 / 5,
		ProfitMargin:      0.22,
		QualityRating:     58,
		TechAdvantage:     55,
		BrandPower:        45,
		DistributionReach: 40,
		EmployeeCount:     40,
		PricingStrategy:   corporation.PricingCompetitive,
	}
}

func founderTicker(name string) string {
	letters := make([]rune, 0, 4)
	for _, r := range strings.ToUpper(name) {
		if r >= 'A' && r <= 'Z' {
			letters = append(letters, r)
			if len(letters) == 4 {
				break
			}
		}
	}
	if len(letters) == 0 {
		letters = []rune("NOVA")
	}
	return string(letters)
}

func (app *App) newIndependentDirector(countryID, corpID string, index int) *person.Person {
	culture := ""
	if country := app.World.Countries[countryID]; country != nil {
		culture = country.Culture
	}
	first, last := "Alex", "Sterling"
	if app.Content != nil && len(app.Content.CultureNames) > 0 {
		names, ok := app.Content.CultureNames[culture]
		if !ok {
			cultures := make([]string, 0, len(app.Content.CultureNames))
			for key := range app.Content.CultureNames {
				cultures = append(cultures, key)
			}
			sort.Strings(cultures)
			names = app.Content.CultureNames[cultures[app.PRNG.Intn(len(cultures))]]
		}
		if len(names.FirstNamesMale) > 0 && len(names.Surnames) > 0 {
			first = names.FirstNamesMale[app.PRNG.Intn(len(names.FirstNamesMale))]
			last = names.Surnames[app.PRNG.Intn(len(names.Surnames))]
		}
	}
	id := fmt.Sprintf("person_dir_%s_%d_%d", corpID, app.Calendar.TotalWeeks, index)
	candidate := &person.Person{
		ID:             id,
		FirstName:      first,
		LastName:       last,
		Gender:         "Masculino",
		BirthYear:      app.Calendar.Year - 52,
		Age:            52,
		CountryID:      countryID,
		Wealth:         2_000_000,
		Salary:         180_000,
		Health:         92,
		Energy:         88,
		PublicTrust:    60,
		Role:           person.RoleBoardDirector,
		EmployerCorpID: corpID,
		PositionTitle:  "Conselheiro Independente",
		IsAlive:        true,
		Attributes: person.AttributeSet{
			Intelligence: 72, Finance: 70, Leadership: 68, Politics: 65, Network: 70,
		},
	}
	app.World.People[id] = candidate
	return candidate
}

// SetOwnCompensationCommand submits the CEO package to the board. Excessively
// large packages create governance risk even when approved.
type SetOwnCompensationCommand struct {
	AnnualSalary int64
}

func (c SetOwnCompensationCommand) Execute(app *App) error {
	if app.World.IsPlayerJailed() {
		return fmt.Errorf("você está preso e não pode renegociar remuneração")
	}
	corp := app.World.GetPlayerCorp()
	player := app.World.GetPlayer()
	if corp == nil || player == nil {
		return fmt.Errorf("corporação indisponível")
	}
	if corp.CEO_ID != player.ID {
		return fmt.Errorf("apenas o CEO em exercício pode renegociar o próprio pacote")
	}
	salary := c.AnnualSalary
	if salary < 0 {
		salary = 0
	}
	if salary > 20_000_000 {
		salary = 20_000_000
	}
	if salary == player.Salary {
		return fmt.Errorf("o pacote atual já é %s por ano", formatMoney(salary))
	}
	prop := corporation.BoardProposal{
		ID:              fmt.Sprintf("prop_comp_%d", app.Calendar.TotalWeeks),
		Type:            corporation.ProposalExecutiveCompensation,
		Title:           "Pacote de Remuneração do CEO",
		Description:     fmt.Sprintf("Aprovar remuneração anual de %s para %s.", formatMoney(salary), player.FullName()),
		Cost:            salary,
		TargetID:        player.ID,
		ExpectedBenefit: "Alinhamento do executivo e retenção de talento.",
	}
	corp.EvaluateBoardProposal(&prop)
	if !prop.Passed {
		app.World.PendingBoardVote = &prop
		return fmt.Errorf("o conselho rejeitou o pacote (%.1f%% a favor)", prop.TotalWeightFor)
	}
	player.Salary = salary
	if salary > 5_000_000 || (corp.TrailingAnnualRevenue > 0 && salary > corp.TrailingAnnualRevenue/50) {
		app.World.RelatedPartyRisk = minCommandInt(100, app.World.RelatedPartyRisk+8)
		corp.PublicTrust = maxIntCommand(0, corp.PublicTrust-2)
		app.World.Archive.AddNews(app.Calendar.String(), "Governança",
			fmt.Sprintf("Pacote Milionário de %s Gera Críticas", player.FullName()),
			fmt.Sprintf("A remuneração anual de %s foi aprovada pelo conselho, mas acionistas minoritários questionam o valor.", formatMoney(salary)),
			"Executive Wire")
	}
	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Remuneração Executiva", fmt.Sprintf("O conselho aprovou pacote anual de %s para o CEO.", formatMoney(salary)), "Carreira")
	return nil
}

// LobbyBillCommand funds support or opposition for a specific bill. The money
// is corporate and the effect is visible to the player through the support
// score, but the final vote remains institutional.
type LobbyBillCommand struct {
	BillID  string
	Support bool
	Amount  int64
}

func (c LobbyBillCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	bill, _ := sim.FindBill(app.World, c.BillID)
	if bill == nil {
		return fmt.Errorf("projeto de lei não encontrado ou já decidido")
	}
	amount := c.Amount
	if amount < 1_000_000 {
		return fmt.Errorf("lobby de projeto exige ao menos $1M")
	}
	if amount > 50_000_000 {
		amount = 50_000_000
	}
	if corp.Cash < amount {
		return fmt.Errorf("caixa insuficiente para a campanha legislativa")
	}
	corp.Cash -= amount
	gain := int(math.Sqrt(float64(amount)/1_000_000.0) * 4)
	if gain < 1 {
		gain = 1
	}
	if !c.Support {
		gain = -gain
	}
	bill.PlayerSupport = clampIntCommand(bill.PlayerSupport+gain, -100, 100)
	corp.GovAccess = minCommandInt(100, corp.GovAccess+1)
	return nil
}

// DonateToPartyCommand funds a party's permanent machine, shifting its
// popularity ahead of the next election.
type DonateToPartyCommand struct {
	PartyID string
	Amount  int64
}

func (c DonateToPartyCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if c.Amount < 1_000_000 {
		return fmt.Errorf("doação mínima é $1M")
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("caixa insuficiente para a doação")
	}
	var target *politics.PoliticalParty
	for _, parliament := range app.World.Parliaments {
		if parliament == nil {
			continue
		}
		for i := range parliament.Parties {
			if parliament.Parties[i].ID == c.PartyID {
				target = &parliament.Parties[i]
				break
			}
		}
	}
	if target == nil {
		return fmt.Errorf("partido não encontrado")
	}
	corp.Cash -= c.Amount
	gain := math.Sqrt(float64(c.Amount)/1_000_000.0) * 1.2
	target.Popularity = math.Min(95, target.Popularity+gain)
	corp.GovAccess = minCommandInt(100, corp.GovAccess+int(gain/2))
	return nil
}

func clampIntCommand(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func activeCriminalCase(app *App) *justice.CriminalCase {
	if app == nil || app.World == nil || app.World.CriminalCase == nil || !app.World.CriminalCase.IsActive() {
		return nil
	}
	return app.World.CriminalCase
}

// HireDefenseLawyerCommand improves the defense quality that offsets evidence.
type HireDefenseLawyerCommand struct {
	Amount int64
}

func (c HireDefenseLawyerCommand) Execute(app *App) error {
	player := app.World.GetPlayer()
	cc := app.World.CriminalCase
	if player == nil || cc == nil || !cc.IsActive() || cc.Stage == justice.StageTrial && cc.WeeksInStage >= 3 {
		return fmt.Errorf("não há fase processual útil para contratar defesa")
	}
	if c.Amount < 1_000_000 {
		return fmt.Errorf("honorários mínimos de $1M")
	}
	if player.Wealth < c.Amount {
		return fmt.Errorf("patrimônio pessoal insuficiente para os honorários")
	}
	player.Wealth -= c.Amount
	gain := int(math.Sqrt(float64(c.Amount)/1_000_000.0) * 5)
	cc.DefenseQuality = clampIntCommand(cc.DefenseQuality+gain, 0, 100)
	cc.LastOutcome = fmt.Sprintf("Banca de defesa contratada: +%d de qualidade técnica.", gain)
	return nil
}

// NegotiatePleaCommand accepts a criminal plea: a heavy fine and a record, but
// no prison time. It is only available after formal charges.
type NegotiatePleaCommand struct{}

func (c NegotiatePleaCommand) Execute(app *App) error {
	player := app.World.GetPlayer()
	cc := app.World.CriminalCase
	if player == nil || cc == nil || (cc.Stage != justice.StageProsecution && cc.Stage != justice.StageTrial) {
		return fmt.Errorf("delação disponível apenas na fase de denúncia ou julgamento")
	}
	fine := player.Wealth / 6
	if fine > 20_000_000 {
		fine = 20_000_000
	}
	if fine < 1_000_000 {
		fine = 1_000_000
	}
	if player.Wealth < fine {
		return fmt.Errorf("patrimônio insuficiente para a multa da delação")
	}
	player.Wealth -= fine
	cc.Stage = justice.StagePlea
	cc.Fine = fine
	cc.Verdict = "Delação premiada: multa e antecedentes, sem prisão"
	cc.LastOutcome = fmt.Sprintf("Delação homologada. Multa de %s e registro criminal, sem pena de prisão.", formatMoney(fine))
	app.World.RelatedPartyRisk = clampIntCommand(app.World.RelatedPartyRisk-20, 0, 100)
	app.World.Archive.AddNews(app.Calendar.String(), "Justiça", "Delação Premiada Homologada",
		fmt.Sprintf("O controlador pagou %s e colaborou com a investigação, evitando a prisão.", formatMoney(fine)), "Gazeta Jurídica")
	return nil
}

// DestroyEvidenceCommand uses slush-fund cash to obstruct the investigation.
type DestroyEvidenceCommand struct{}

func (c DestroyEvidenceCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	cc := app.World.CriminalCase
	if fam == nil || cc == nil || !cc.IsActive() {
		return fmt.Errorf("não há processo ativo")
	}
	cost := int64(3_000_000)
	if fam.SlushFundCash < cost {
		return fmt.Errorf("caixa dois insuficiente para apagar rastros")
	}
	fam.SlushFundCash -= cost
	if app.PRNG.Chance(0.55 + float64(cc.DefenseQuality)/300) {
		cc.Evidence = clampIntCommand(cc.Evidence-20, 0, 100)
		cc.LastOutcome = "Registros e mensagens foram apagados antes da perícia."
	} else {
		cc.Evidence = clampIntCommand(cc.Evidence+25, 0, 100)
		cc.Charge += " + obstrução de justiça"
		cc.LastOutcome = "A perícia recuperou os arquivos apagados e a obstrução virou nova acusação."
	}
	return nil
}

// LobbyProsecutorCommand uses corporate access to soften the prosecution.
type LobbyProsecutorCommand struct {
	Amount int64
}

func (c LobbyProsecutorCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	cc := app.World.CriminalCase
	if corp == nil || cc == nil || !cc.IsActive() {
		return fmt.Errorf("não há processo ativo")
	}
	if c.Amount < 1_000_000 || corp.Cash < c.Amount {
		return fmt.Errorf("caixa corporativo insuficiente para a articulação")
	}
	corp.Cash -= c.Amount
	gain := int(math.Sqrt(float64(c.Amount)/1_000_000.0) * 2)
	if app.PRNG.Chance(0.25) {
		cc.Evidence = clampIntCommand(cc.Evidence+10, 0, 100)
		cc.LastOutcome = "A articulação vazou e o Ministério Público pediu prisão preventiva."
	} else {
		cc.Evidence = clampIntCommand(cc.Evidence-gain, 0, 100)
		cc.LastOutcome = fmt.Sprintf("Acesso político reduziu a pressão probatória em %d pontos.", gain)
	}
	app.World.RelatedPartyRisk = clampIntCommand(app.World.RelatedPartyRisk+4, 0, 100)
	return nil
}

// FleeToExileCommand closes an active case through political exile.
type FleeToExileCommand struct {
	CountryID string
}

func (c FleeToExileCommand) Execute(app *App) error {
	return sim.ExilePlayer(app.World, &app.Calendar, c.CountryID)
}

// SeekPardonCommand asks a friendly government to pardon a convicted CEO.
type SeekPardonCommand struct{}

func (c SeekPardonCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	cc := app.World.CriminalCase
	if cc == nil || (cc.Stage != justice.StageConvicted && cc.JailedWeeksRemain <= 0) {
		return fmt.Errorf("não há condenação elegível a perdão")
	}
	if corp == nil || corp.GovAccess < 60 {
		return fmt.Errorf("acesso governamental insuficiente para um perdão político (mínimo 60)")
	}
	parl := app.World.Parliaments[corp.CountryID]
	if parl == nil {
		return fmt.Errorf("parlamento indisponível")
	}
	ruling := parl.GetRulingParty()
	if ruling == nil || ruling.CorporateAffinity < 55 {
		return fmt.Errorf("o governo em exercício não é favorável ao perdão")
	}
	cost := int64(25_000_000)
	fam := app.World.GetPlayerFamily()
	player := app.World.GetPlayer()
	paid := false
	if fam != nil && fam.TrustFundCash >= cost {
		fam.TrustFundCash -= cost
		paid = true
	} else if player != nil && player.Wealth >= cost {
		player.Wealth -= cost
		paid = true
	}
	if !paid {
		return fmt.Errorf("recursos insuficientes para financiar a articulação do perdão")
	}
	cc.Stage = justice.StageClosed
	cc.JailedWeeksRemain = 0
	cc.Verdict = "Perdão político"
	cc.LastOutcome = "O governo concedeu perdão político em troca de apoio e compensações."
	app.World.RelatedPartyRisk = clampIntCommand(app.World.RelatedPartyRisk-20, 0, 100)
	app.World.Archive.AddNews(app.Calendar.String(), "Justiça", "Perdão Político Concedido",
		"O governo concedeu perdão ao controlador, encerrando a pena e reabilitando seus direitos políticos.", "Gazeta Jurídica")
	return nil
}
