package app

import (
	"fmt"
	"hegemon/internal/domain/ai"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/family"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/domain/international"
	"hegemon/internal/domain/media"
	"hegemon/internal/domain/person"
	"hegemon/internal/domain/politics"
	"hegemon/internal/domain/situation"
	"hegemon/internal/sim"
	"math"
	"sort"
	"strings"
)

// Command represents a player-initiated intent.
type Command interface {
	Execute(app *App) error
}

// AcquireMediaHouseCommand purchases an independent outlet with corporate
// cash, turning ownership into an operating asset rather than a free modifier.
type AcquireMediaHouseCommand struct {
	MediaHouseID string
}

func (c AcquireMediaHouseCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	outlet := app.World.MediaHouses[c.MediaHouseID]
	if corp == nil || outlet == nil {
		return fmt.Errorf("corporação ou veículo de mídia não encontrado")
	}
	if outlet.OwnerCorpID != "" {
		return fmt.Errorf("%s já possui controlador", outlet.Name)
	}
	price := int64(float64(outlet.Valuation) * 1.15)
	if corp.Cash < price {
		return fmt.Errorf("aquisição exige %s em caixa", formatCommandMoney(price))
	}
	corp.Cash -= price
	outlet.OwnerCorpID = corp.ID
	outlet.Cash += price
	app.World.Archive.AddNews(app.Calendar.String(), "Mídia & Poder",
		fmt.Sprintf("%s Adquire Controle de %s", corp.Name, outlet.Name),
		fmt.Sprintf("Operação de %s coloca uma rede de alcance %d sob o grupo corporativo.", formatCommandMoney(price), outlet.AudienceReach),
		"Media Ownership Review")
	return nil
}

// SetEditorialAgendaCommand changes what an owned outlet consistently covers.
type SetEditorialAgendaCommand struct {
	MediaHouseID string
	TargetIssue  string
}

func (c SetEditorialAgendaCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	outlet := app.World.MediaHouses[c.MediaHouseID]
	if corp == nil || outlet == nil || outlet.OwnerCorpID != corp.ID {
		return fmt.Errorf("somente o controlador pode definir a agenda editorial")
	}
	if c.TargetIssue == "" {
		return fmt.Errorf("tema editorial obrigatório")
	}
	outlet.EditorialAgenda = c.TargetIssue
	return nil
}

// LaunchMediaCampaignCommand funds a time-bound editorial campaign through an
// owned outlet. Credibility and reach govern impact and backlash.
type LaunchMediaCampaignCommand struct {
	MediaHouseID string
	TargetIssue  string
	Tone         string
	WeeklyBudget int64
	Weeks        int
}

func (c LaunchMediaCampaignCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	outlet := app.World.MediaHouses[c.MediaHouseID]
	if corp == nil || outlet == nil || outlet.OwnerCorpID != corp.ID {
		return fmt.Errorf("a campanha exige um veículo de mídia controlado")
	}
	validIssues := map[string]bool{"Custo de Vida": true, "Empregos": true, "Monopólios": true, "Defesa": true, "Saúde": true, "Corrupção": true, "Transição Verde": true}
	if !validIssues[c.TargetIssue] {
		return fmt.Errorf("tema editorial inválido: %s", c.TargetIssue)
	}
	budget := c.WeeklyBudget
	if budget < 500_000 {
		budget = 500_000
	}
	weeks := c.Weeks
	if weeks < 4 {
		weeks = 4
	} else if weeks > 26 {
		weeks = 26
	}
	if corp.Cash < budget*int64(weeks) {
		return fmt.Errorf("caixa não cobre o compromisso editorial de %s", formatCommandMoney(budget*int64(weeks)))
	}
	outlet.EditorialAgenda = c.TargetIssue
	app.World.MediaCampaigns = append(app.World.MediaCampaigns, media.Campaign{
		ID:     fmt.Sprintf("media_campaign_%d_%d", app.Calendar.TotalWeeks, len(app.World.MediaCampaigns)+1),
		CorpID: corp.ID, MediaHouseID: outlet.ID, CountryID: outlet.CountryID,
		TargetIssue: c.TargetIssue, Tone: c.Tone, WeeklyBudget: budget,
		RemainingWeeks: weeks, BacklashRisk: 0.08,
	})
	return nil
}

func formatCommandMoney(amount int64) string {
	if amount >= 1_000_000_000 {
		return fmt.Sprintf("$%.1fB", float64(amount)/1_000_000_000)
	}
	return fmt.Sprintf("$%dM", amount/1_000_000)
}

// SecureSupplyContractCommand adds a second-country supplier for one critical
// input, reducing exposure without creating inventory from nothing.
type SecureSupplyContractCommand struct {
	DivisionIndex int
	InputSectorID string
	WeeklyUnits   float64
	DurationWeeks int
}

// RecruitExecutiveCommand negotiates a real employment contract, pays a
// signing bonus and expenses any dilutive stock grant.
type RecruitExecutiveCommand struct {
	CandidateID       string
	AnnualSalary      int64
	SigningBonus      int64
	EquityGrantShares int64
}

// StartAcquisitionCommand opens diligence; ownership changes only after every
// financing, regulatory and shareholder gate succeeds.
type StartAcquisitionCommand struct {
	TargetCorpID    string
	OfferPremiumPct float64
}

func (c StartAcquisitionCommand) Execute(app *App) error {
	acquirer := app.World.GetPlayerCorp()
	target := app.World.Corporations[c.TargetCorpID]
	if acquirer == nil || target == nil || target.ID == acquirer.ID || target.IsBankrupt || target.ParentCorpID != "" {
		return fmt.Errorf("companhia-alvo indisponível para aquisição")
	}
	if app.World.MergerDeals == nil {
		app.World.MergerDeals = make(map[string]*corporation.MergerDeal)
	}
	for _, deal := range app.World.MergerDeals {
		if deal.TargetCorpID == target.ID && deal.Stage != corporation.MergerFailed && deal.Stage != corporation.MergerCompleted {
			return fmt.Errorf("já existe transação ativa envolvendo %s", target.Name)
		}
	}
	premium := c.OfferPremiumPct
	if premium < 0.10 {
		premium = 0.10
	} else if premium > 0.75 {
		premium = 0.75
	}
	offer := int64(float64(target.Valuation) * (1 + premium))
	diligenceFee := offer / 100
	if diligenceFee < 2_000_000 {
		diligenceFee = 2_000_000
	}
	if acquirer.Cash < diligenceFee {
		return fmt.Errorf("diligência exige %s em assessoria", formatCommandMoney(diligenceFee))
	}
	proposal := corporation.BoardProposal{ID: fmt.Sprintf("prop_ma_%d", app.Calendar.TotalWeeks), Type: corporation.ProposalLargeAcquisition, Title: "Aquisição de " + target.Name, Description: fmt.Sprintf("Oferta indicativa de %s com prêmio de %.0f%%.", formatCommandMoney(offer), premium*100), Cost: offer, TargetID: target.ID, TargetName: target.Name, ExpectedBenefit: "Controle, escala e sinergias operacionais condicionadas à integração."}
	acquirer.EvaluateBoardProposal(&proposal)
	app.World.PendingBoardVote = &proposal
	if !proposal.Passed {
		return fmt.Errorf("conselho rejeitou a abertura da transação (%.1f%% favoráveis)", proposal.TotalWeightFor)
	}
	acquirer.Cash -= diligenceFee
	overlap := 0
	for _, left := range acquirer.Divisions {
		for _, right := range target.Divisions {
			if left.SectorID == right.SectorID {
				overlap++
			}
		}
	}
	culture := 58
	if acquirer.CountryID == target.CountryID {
		culture += 18
	}
	if acquirer.Personality == target.Personality {
		culture += 14
	}
	id := fmt.Sprintf("merger_%d_%d", app.Calendar.TotalWeeks, len(app.World.MergerDeals)+1)
	app.World.MergerDeals[id] = &corporation.MergerDeal{ID: id, AcquirerCorpID: acquirer.ID, TargetCorpID: target.ID, OfferValue: offer, OfferPremiumPct: premium, Stage: corporation.MergerDueDiligence, StageWeeksRemaining: 8, AntitrustRisk: minCommandInt(95, 20+overlap*22), CultureCompatibility: minCommandInt(100, culture), TargetSynergyAnnual: int64(float64(target.TrailingAnnualRevenue) * 0.05), CreatedWeek: app.Calendar.TotalWeeks}
	app.World.Archive.AddNews(app.Calendar.String(), "M&A", fmt.Sprintf("%s Confirma Negociações para Adquirir %s", acquirer.Name, target.Name), "Assessores iniciaram auditoria de contratos, passivos, tecnologia e cadeia de suprimentos.", "DealBook")
	return nil
}

func minCommandInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// EstablishFamilyHoldingCommand transfers personal voting shares into a
// governed family vehicle without altering total shares.
type EstablishFamilyHoldingCommand struct {
	TransferPct  float64
	VotingPolicy string
}

func (c EstablishFamilyHoldingCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	player := app.World.GetPlayer()
	if fam == nil || player == nil {
		return fmt.Errorf("dinastia ou protagonista indisponível")
	}
	legalCost := int64(3_000_000)
	if player.Wealth < legalCost {
		return fmt.Errorf("estruturação jurídica exige $3M de patrimônio pessoal")
	}
	transferPct := c.TransferPct
	if transferPct <= 0 || transferPct > 1 {
		transferPct = 0.35
	}
	if fam.Holding == nil {
		fam.Holding = &family.HoldingCompany{ID: "holding_" + fam.ID, Name: fam.Surname + " Participações & Trust", ChairPersonID: player.ID, VotingPolicy: "Controle de Longo Prazo", JurisdictionID: fam.OriginCountryID, GovernanceCohesion: 80, FoundedYear: app.Calendar.Year}
		player.Wealth -= legalCost
	}
	if c.VotingPolicy != "" {
		fam.Holding.VotingPolicy = c.VotingPolicy
	}
	transferred := int64(0)
	for _, corp := range app.World.Corporations {
		owned := corp.CapTable[player.ID]
		shares := int64(float64(owned) * transferPct)
		if shares > 0 {
			if err := corp.TransferShares(player.ID, fam.ID, shares); err != nil {
				return err
			}
			transferred += shares
		}
	}
	if transferred == 0 {
		return fmt.Errorf("nenhuma participação pessoal disponível para integralização")
	}
	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(), "Fundação da Holding Familiar", fmt.Sprintf("%d ações foram integralizadas em %s, sujeitas à governança coletiva da Casa.", transferred, fam.Holding.Name), "Dinastia")
	return nil
}

// ConveneFamilyCouncilCommand spends trust cash on a real governance process
// that repairs branch cohesion after inheritance and control disputes.
type ConveneFamilyCouncilCommand struct{}

func (c ConveneFamilyCouncilCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	if fam == nil || fam.Holding == nil {
		return fmt.Errorf("uma holding familiar deve existir antes do conselho de sócios")
	}
	cost := int64(2_000_000)
	if fam.TrustFundCash < cost {
		return fmt.Errorf("fundo familiar precisa de $2M para assessoria e acordo de acionistas")
	}
	fam.TrustFundCash -= cost
	for i := range fam.Branches {
		fam.Branches[i].Loyalty = minCommandInt(100, fam.Branches[i].Loyalty+12)
	}
	fam.Holding.GovernanceCohesion = minCommandInt(100, fam.Holding.GovernanceCohesion+10)
	return nil
}

func (c RecruitExecutiveCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	candidate := app.World.People[c.CandidateID]
	if corp == nil || candidate == nil || !candidate.IsAlive || candidate.EmployerCorpID != "" || candidate.Contract == nil {
		return fmt.Errorf("candidato executivo indisponível")
	}
	role := candidate.Contract.Role
	asking := candidate.Contract.AnnualSalary
	salary := c.AnnualSalary
	if salary <= 0 {
		salary = int64(float64(asking) * 1.10)
	}
	bonus := c.SigningBonus
	if bonus <= 0 {
		bonus = salary / 2
	}
	if salary < int64(float64(asking)*0.85) {
		candidate.AddMemory(person.MemoryFact{ID: fmt.Sprintf("offer_refused_%d", app.Calendar.TotalWeeks), Type: person.MemoryRefused, Description: "Recusou proposta abaixo de sua remuneração de reserva.", Year: app.Calendar.Year, Week: app.Calendar.Week, WithCorpID: corp.ID})
		return fmt.Errorf("%s recusou remuneração abaixo da expectativa de %s", candidate.FullName(), formatCommandMoney(asking))
	}
	if corp.Cash < bonus {
		return fmt.Errorf("caixa insuficiente para bônus de assinatura de %s", formatCommandMoney(bonus))
	}
	var incumbentID string
	switch role {
	case person.RoleCFO:
		incumbentID = corp.CFO_ID
	case person.RoleCOO:
		incumbentID = corp.COO_ID
	case person.RoleCTO, person.RoleCRO:
		incumbentID = corp.CTO_ID
	}
	if incumbent := app.World.People[incumbentID]; incumbent != nil && incumbent.ID != app.World.PlayerPersonID {
		incumbent.AddMemory(person.MemoryFact{ID: fmt.Sprintf("fired_%d", app.Calendar.TotalWeeks), Type: person.MemoryFired, Description: "Substituído após contratação de executivo externo.", Year: app.Calendar.Year, Week: app.Calendar.Week, WithCorpID: corp.ID, ImpactLoyalty: -30, ImpactRivalry: 20})
		incumbent.EmployerCorpID = ""
		incumbent.Role = person.RoleUnemployed
		if incumbent.Contract != nil {
			incumbent.Contract.CorpID = ""
			incumbent.Contract.Morale = 15
		}
		app.World.ExecutiveMarket = append(app.World.ExecutiveMarket, incumbent.ID)
	}
	corp.Cash -= bonus
	candidate.Wealth += bonus
	grant := c.EquityGrantShares
	if grant <= 0 {
		grant = corp.TotalShares / 1000
	}
	if grant > 0 {
		expense := int64(float64(grant) * corp.SharePrice)
		if err := corp.IssueNewShares(candidate.ID, grant, 0); err != nil {
			return err
		}
		corp.QuarterNetIncome -= expense
		corp.AnnualNetIncome -= expense
	}
	candidate.EmployerCorpID = corp.ID
	candidate.Role = role
	candidate.PositionTitle = fmt.Sprintf("%s de %s", role, corp.Name)
	candidate.Salary = salary
	candidate.Contract = &person.EmploymentContract{CorpID: corp.ID, Role: role, AnnualSalary: salary, TargetBonusPct: 0.30, SigningBonus: bonus, EquityGrantShares: grant, RemainingWeeks: 208, NonCompeteWeeks: 26, Morale: 82, PerformanceRating: candidate.Attributes.OverallScore()}
	candidate.AddMemory(person.MemoryFact{ID: fmt.Sprintf("hired_%d", app.Calendar.TotalWeeks), Type: person.MemoryHired, Description: fmt.Sprintf("Contratado para liderar como %s.", role), Year: app.Calendar.Year, Week: app.Calendar.Week, WithCorpID: corp.ID, ImpactTrust: 10, ImpactLoyalty: 15})
	switch role {
	case person.RoleCFO:
		corp.CFO_ID = candidate.ID
	case person.RoleCOO:
		corp.COO_ID = candidate.ID
	case person.RoleCTO, person.RoleCRO:
		corp.CTO_ID = candidate.ID
	}
	filtered := app.World.ExecutiveMarket[:0]
	for _, id := range app.World.ExecutiveMarket {
		if id != candidate.ID {
			filtered = append(filtered, id)
		}
	}
	app.World.ExecutiveMarket = filtered
	app.World.Archive.AddNews(app.Calendar.String(), "Mercado Executivo", fmt.Sprintf("%s Recruta %s como %s", corp.Name, candidate.FullName(), role), fmt.Sprintf("Pacote inclui salário de %s, bônus e %d ações sujeitas a risco de mercado.", formatCommandMoney(salary), grant), "Executive Search Daily")
	return nil
}

func (c SecureSupplyContractCommand) Execute(app *App) error {
	buyer := app.World.GetPlayerCorp()
	if buyer == nil || c.DivisionIndex < 0 || c.DivisionIndex >= len(buyer.Divisions) {
		return fmt.Errorf("filial de destino não encontrada")
	}
	div := &buyer.Divisions[c.DivisionIndex]
	inputID := c.InputSectorID
	if inputID == "" {
		keys := make([]string, 0, len(div.InputRequirements))
		for key := range div.InputRequirements {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		if len(keys) == 0 {
			return fmt.Errorf("esta filial não depende de insumos externos críticos")
		}
		inputID = keys[0]
	}
	if div.InputRequirements[inputID] <= 0 {
		return fmt.Errorf("%s não é insumo desta filial", inputID)
	}
	existingCountries := make(map[string]bool)
	for _, contract := range app.World.SupplyContracts {
		if contract.BuyerDivisionID == div.ID && contract.InputSectorID == inputID {
			if supplier := app.World.Corporations[contract.SupplierCorpID]; supplier != nil {
				existingCountries[supplier.CountryID] = true
			}
		}
	}
	corpIDs := make([]string, 0, len(app.World.Corporations))
	for id := range app.World.Corporations {
		corpIDs = append(corpIDs, id)
	}
	sort.Strings(corpIDs)
	var supplier *corporation.Corporation
	for _, id := range corpIDs {
		candidate := app.World.Corporations[id]
		if candidate == nil || candidate.ID == buyer.ID || candidate.IsBankrupt || candidate.FindDivisionBySector(inputID) == nil || existingCountries[candidate.CountryID] {
			continue
		}
		supplier = candidate
		break
	}
	if supplier == nil {
		return fmt.Errorf("nenhum fornecedor alternativo em outra jurisdição está disponível")
	}
	node := app.World.SupplyChains[inputID]
	if node == nil {
		return fmt.Errorf("mercado físico de %s indisponível", inputID)
	}
	setupCost := int64(2_000_000)
	if buyer.Cash < setupCost {
		return fmt.Errorf("homologação do fornecedor exige $2M")
	}
	buyer.Cash -= setupCost
	units := c.WeeklyUnits
	if units <= 0 {
		units = div.InputRequirements[inputID] * 0.65
	}
	duration := c.DurationWeeks
	if duration <= 0 {
		duration = 156
	}
	app.World.SupplyContracts = append(app.World.SupplyContracts, international.SupplyContract{
		ID:          fmt.Sprintf("supply_player_%d_%d", app.Calendar.TotalWeeks, len(app.World.SupplyContracts)+1),
		BuyerCorpID: buyer.ID, BuyerDivisionID: div.ID, SupplierCorpID: supplier.ID,
		InputSectorID: inputID, WeeklyUnits: units,
		UnitPrice: int64(float64(node.SpotPricePerUnit) * 1.08), Reliability: 0.97,
		RemainingWeeks: duration, IsDiversified: true,
	})
	return nil
}

// AdvanceTurnCommand advances simulation by N weeks.
type AdvanceTurnCommand struct {
	Weeks int
}

func (c AdvanceTurnCommand) Execute(app *App) error {
	weeks := c.Weeks
	if weeks <= 0 {
		weeks = 1
	}
	for i := 0; i < weeks; i++ {
		if app.World.PendingEvent != nil && i > 0 {
			// Stop fast-forwarding if an event popped up
			break
		}
		if err := app.StepWeek(); err != nil {
			return err
		}
	}
	return nil
}

// AdvanceTutorialCommand dismisses the current contextual lesson. It changes
// no simulation value and is saved with the campaign.
type AdvanceTutorialCommand struct{}

func (AdvanceTutorialCommand) Execute(app *App) error {
	if app.World == nil || !app.World.Tutorial.Enabled || app.World.Tutorial.Completed {
		return fmt.Errorf("tutorial já foi concluído ou desativado")
	}
	app.World.Tutorial.Step++
	if app.World.Tutorial.Step >= 7 {
		app.World.Tutorial.Completed = true
		app.World.Tutorial.Enabled = false
	}
	return nil
}

// SelectEventChoiceCommand resolves a pending event.
type SelectEventChoiceCommand struct {
	ChoiceIndex int
}

// ResolveEventCommand is an alias for SelectEventChoiceCommand.
type ResolveEventCommand = SelectEventChoiceCommand

func (c SelectEventChoiceCommand) Execute(app *App) error {
	w := app.World
	if w.PendingEvent == nil {
		return fmt.Errorf("nenhum evento pendente para resolução")
	}
	if c.ChoiceIndex < 0 || c.ChoiceIndex >= len(w.PendingEvent.Choices) {
		return fmt.Errorf("índice de decisão inválido: %d", c.ChoiceIndex)
	}

	choice := w.PendingEvent.Choices[c.ChoiceIndex]
	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()
	playerFam := w.GetPlayerFamily()

	// Deterministic hostile rival used by offensive event effects.
	hostileRival := func() *corporation.Corporation {
		if w.Nemesis != nil && w.Nemesis.ArchRivalCorpID != "" {
			if c := w.Corporations[w.Nemesis.ArchRivalCorpID]; c != nil && !c.IsBankrupt && c.ID != w.PlayerCorpID {
				return c
			}
		}
		ids := make([]string, 0, len(w.Corporations))
		for id := range w.Corporations {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			c := w.Corporations[id]
			if c != nil && !c.IsBankrupt && id != w.PlayerCorpID {
				return c
			}
		}
		return nil
	}

	if choice.Cost > 0 {
		if player != nil && player.Wealth >= choice.Cost {
			player.Wealth -= choice.Cost
		} else if playerCorp != nil && playerCorp.Cash >= choice.Cost {
			playerCorp.Cash -= choice.Cost
		} else {
			return fmt.Errorf("recursos insuficientes para custear esta decisão (necessário $%d)", choice.Cost)
		}
	}

	if choice.CashGain > 0 && player != nil {
		player.Wealth += choice.CashGain
	}
	if choice.PrestigeGain != 0 && playerFam != nil {
		playerFam.Prestige += choice.PrestigeGain
		if playerFam.Prestige < 0 {
			playerFam.Prestige = 0
		} else if playerFam.Prestige > 100 {
			playerFam.Prestige = 100
		}
	}
	if choice.PublicTrustGain != 0 && player != nil {
		player.PublicTrust += choice.PublicTrustGain
		if player.PublicTrust < 0 {
			player.PublicTrust = 0
		} else if player.PublicTrust > 100 {
			player.PublicTrust = 100
		}
	}
	if choice.GovAccessGain != 0 && playerCorp != nil {
		playerCorp.GovAccess += choice.GovAccessGain
		if playerCorp.GovAccess < 0 {
			playerCorp.GovAccess = 0
		} else if playerCorp.GovAccess > 100 {
			playerCorp.GovAccess = 100
		}
	}
	if choice.HealthGain != 0 && player != nil {
		player.Health += choice.HealthGain
		if player.Health < 0 {
			player.Health = 0
		} else if player.Health > 100 {
			player.Health = 100
		}
	}
	if choice.TechBonus != 0 && playerCorp != nil {
		playerCorp.TechRating += choice.TechBonus
		if playerCorp.TechRating > 100 {
			playerCorp.TechRating = 100
		}
	}
	if choice.MarginDelta != 0 && playerCorp != nil {
		for i := range playerCorp.Divisions {
			playerCorp.Divisions[i].ProfitMargin += choice.MarginDelta
			if playerCorp.Divisions[i].ProfitMargin < 0.05 {
				playerCorp.Divisions[i].ProfitMargin = 0.05
			}
		}
	}
	if choice.CounterIntelGain != 0 && playerCorp != nil {
		playerCorp.CounterIntelRating += choice.CounterIntelGain
		if playerCorp.CounterIntelRating > 100 {
			playerCorp.CounterIntelRating = 100
		}
	}
	if choice.DebtReduction > 0 && playerCorp != nil {
		if len(playerCorp.DebtFacilities) > 0 {
			facility := &playerCorp.DebtFacilities[0]
			if facility.Principal > choice.DebtReduction {
				facility.Principal -= choice.DebtReduction
			} else {
				facility.Principal = 0
			}
			playerCorp.RecalculateDebtTotal()
		}
	} else if choice.DebtReduction < 0 && playerCorp != nil {
		playerCorp.DebtFacilities = append(playerCorp.DebtFacilities, corporation.DebtLine{
			ID:            fmt.Sprintf("debt_event_%d", app.Calendar.TotalWeeks),
			CreditorName:  "Linha de Crédito Estruturada",
			Principal:     -choice.DebtReduction,
			InterestRate:  0.07,
			MaturityWeeks: 208,
			CreditRating:  "Event Finance",
		})
		playerCorp.Cash += -choice.DebtReduction
		playerCorp.RecalculateDebtTotal()
	}
	if choice.NetworkGain != 0 && player != nil {
		player.Attributes.Network += choice.NetworkGain
		if player.Attributes.Network < 0 {
			player.Attributes.Network = 0
		} else if player.Attributes.Network > 100 {
			player.Attributes.Network = 100
		}
	}
	if choice.BoardTension != 0 && playerCorp != nil {
		for i := range playerCorp.Board {
			playerCorp.Board[i].Approval -= choice.BoardTension
			if playerCorp.Board[i].Approval < 0 {
				playerCorp.Board[i].Approval = 0
			} else if playerCorp.Board[i].Approval > 100 {
				playerCorp.Board[i].Approval = 100
			}
		}
	}
	if choice.BoardApprovalDelta != 0 && playerCorp != nil {
		for i := range playerCorp.Board {
			playerCorp.Board[i].Approval += choice.BoardApprovalDelta
			if playerCorp.Board[i].Approval < 0 {
				playerCorp.Board[i].Approval = 0
			} else if playerCorp.Board[i].Approval > 100 {
				playerCorp.Board[i].Approval = 100
			}
		}
	}
	if choice.CapacityBoostPct != 0 && playerCorp != nil {
		for i := range playerCorp.Divisions {
			div := &playerCorp.Divisions[i]
			delta := int64(float64(div.AnnualCapacity) * choice.CapacityBoostPct)
			div.AnnualCapacity += delta
			if div.AnnualCapacity < 1_000_000 {
				div.AnnualCapacity = 1_000_000
			}
		}
	}
	if choice.TargetRivalryDelta != 0 && w.Nemesis != nil {
		w.Nemesis.RivalryScore += choice.TargetRivalryDelta
		if w.Nemesis.RivalryScore < 0 {
			w.Nemesis.RivalryScore = 0
		} else if w.Nemesis.RivalryScore > 100 {
			w.Nemesis.RivalryScore = 100
		}
	}
	if choice.DilutePlayerPct > 0 && playerCorp != nil && player != nil && choice.DilutePlayerPct < 1 {
		shares := int64(float64(playerCorp.TotalShares) * choice.DilutePlayerPct)
		if shares > 0 {
			_ = playerCorp.TransferShares(player.ID, "Public Float", shares)
		}
	}
	if choice.BoardLoyaltyGain != 0 && playerCorp != nil {
		for i := range playerCorp.Board {
			playerCorp.Board[i].Loyalty += choice.BoardLoyaltyGain
			if playerCorp.Board[i].Loyalty < 0 {
				playerCorp.Board[i].Loyalty = 0
			} else if playerCorp.Board[i].Loyalty > 100 {
				playerCorp.Board[i].Loyalty = 100
			}
		}
	}
	if choice.ExecutiveLoyaltyGain != 0 && playerCorp != nil {
		for _, execID := range []string{playerCorp.CEO_ID, playerCorp.CFO_ID, playerCorp.COO_ID, playerCorp.CTO_ID} {
			if exec := w.People[execID]; exec != nil && exec.Contract != nil {
				exec.Contract.Morale += choice.ExecutiveLoyaltyGain
				if exec.Contract.Morale > 100 {
					exec.Contract.Morale = 100
				}
			}
		}
	}
	if choice.RegulatoryRiskDelta != 0 && playerCorp != nil {
		w.InsiderTradingRisk -= int(choice.RegulatoryRiskDelta * 100)
		if w.InsiderTradingRisk < 0 {
			w.InsiderTradingRisk = 0
		}
	}
	if choice.BrandGain != 0 && playerCorp != nil {
		playerCorp.BrandRating += choice.BrandGain
		if playerCorp.BrandRating < 0 {
			playerCorp.BrandRating = 0
		} else if playerCorp.BrandRating > 100 {
			playerCorp.BrandRating = 100
		}
	}
	if choice.IntelRisk != 0 && playerCorp != nil {
		w.InsiderTradingRisk += choice.IntelRisk
		if w.InsiderTradingRisk < 0 {
			w.InsiderTradingRisk = 0
		} else if w.InsiderTradingRisk > 100 {
			w.InsiderTradingRisk = 100
		}
	}
	if choice.ProductivityGain != 0 && playerCorp != nil {
		for i := range playerCorp.Divisions {
			playerCorp.Divisions[i].ProfitMargin += float64(choice.ProductivityGain) / 1000
		}
	}
	if choice.MarginBonus != 0 && playerCorp != nil {
		for i := range playerCorp.Divisions {
			playerCorp.Divisions[i].ProfitMargin += choice.MarginBonus
		}
	}
	if choice.OperationalPenalty != 0 && playerCorp != nil {
		for i := range playerCorp.Divisions {
			playerCorp.Divisions[i].ProfitMargin -= choice.OperationalPenalty
		}
	}
	if playerCorp != nil {
		for i := range playerCorp.Divisions {
			if playerCorp.Divisions[i].ProfitMargin < 0.01 {
				playerCorp.Divisions[i].ProfitMargin = 0.01
			} else if playerCorp.Divisions[i].ProfitMargin > 0.95 {
				playerCorp.Divisions[i].ProfitMargin = 0.95
			}
		}
	}
	if choice.SupplyResilienceGain != 0 && playerCorp != nil {
		for i := range playerCorp.Divisions {
			playerCorp.Divisions[i].SupplyRisk -= float64(choice.SupplyResilienceGain)
			if playerCorp.Divisions[i].SupplyRisk < 0 {
				playerCorp.Divisions[i].SupplyRisk = 0
			}
		}
	}
	if choice.ValuationDelta != 0 && playerCorp != nil {
		factor := 1 + choice.ValuationDelta
		if factor < 0.1 {
			factor = 0.1
		}
		playerCorp.FundamentalValue = int64(float64(playerCorp.FundamentalValue) * factor)
		playerCorp.SharePrice *= factor
		playerCorp.Valuation = int64(float64(playerCorp.Valuation) * factor)
	}
	if choice.PlayerSharesGain > 0 && playerCorp != nil && player != nil && choice.PlayerSharesGain < 1 {
		shares := int64(float64(playerCorp.TotalShares) * choice.PlayerSharesGain)
		if shares > 0 {
			_ = playerCorp.TransferShares("Public Float", player.ID, shares)
		}
	}
	if choice.MALeverageGain != 0 && playerCorp != nil {
		playerCorp.MAEdge += choice.MALeverageGain
		if playerCorp.MAEdge > 100 {
			playerCorp.MAEdge = 100
		}
	}
	if choice.InternationalBoost > 0 && playerCorp != nil {
		for i := range playerCorp.Divisions {
			div := &playerCorp.Divisions[i]
			if div.CountryID != "" && div.CountryID != playerCorp.CountryID {
				boost := int64(float64(div.AnnualCapacity) * choice.InternationalBoost)
				div.AnnualCapacity += boost
			}
		}
	}
	if choice.ContractRevenueGain > 0 && playerCorp != nil {
		annual := choice.ContractRevenueGain / 3
		if annual < 1 {
			annual = choice.ContractRevenueGain
		}
		sector := "public"
		if len(playerCorp.Divisions) > 0 {
			sector = playerCorp.Divisions[0].SectorID
		}
		w.GovContracts = append(w.GovContracts, politics.GovContract{
			ID:             fmt.Sprintf("gov_contract_event_%d", app.Calendar.TotalWeeks),
			Title:          "Contrato-âncora estratégico",
			SectorID:       sector,
			CountryID:      playerCorp.CountryID,
			AnnualValue:    annual,
			WinnerCorpID:   playerCorp.ID,
			RemainingYears: 3,
		})
	}
	if choice.CreditRatingBoost && playerCorp != nil {
		for i := range playerCorp.DebtFacilities {
			playerCorp.DebtFacilities[i].InterestRate -= 0.005
			if playerCorp.DebtFacilities[i].InterestRate < 0.01 {
				playerCorp.DebtFacilities[i].InterestRate = 0.01
			}
		}
	} else if !choice.CreditRatingBoost && choice.ID == "absorb_higher_interest" && playerCorp != nil {
		for i := range playerCorp.DebtFacilities {
			playerCorp.DebtFacilities[i].InterestRate += 0.005
		}
	}
	if rival := hostileRival(); rival != nil {
		if choice.RivalCashDamage > 0 {
			rival.Cash -= choice.RivalCashDamage
			if rival.Cash < 0 {
				rival.Cash = 0
			}
		}
		if choice.RivalRDSabotage > 0 && len(rival.ActiveRDProjects) > 0 {
			rival.ActiveRDProjects[0].RemainingWeeks += choice.RivalRDSabotage
		}
		if choice.MarketShareOffensive > 0 {
			if len(rival.Divisions) > 0 {
				cut := int64(float64(rival.Divisions[0].AnnualCapacity) * choice.MarketShareOffensive)
				rival.Divisions[0].AnnualCapacity -= cut
				if rival.Divisions[0].AnnualCapacity < 1_000_000 {
					rival.Divisions[0].AnnualCapacity = 1_000_000
				}
			}
			if playerCorp != nil && len(playerCorp.Divisions) > 0 {
				boost := int64(float64(playerCorp.Divisions[0].AnnualCapacity) * choice.MarketShareOffensive / 2)
				playerCorp.Divisions[0].AnnualCapacity += boost
			}
			sim.RefreshMarketShares(w)
		}
	}
	if choice.Marry && player != nil && player.SpouseID == "" {
		spouseID := fmt.Sprintf("spouse_%s_%d", player.ID, app.Calendar.TotalWeeks)
		firstName, lastName := "Eleanor", "Vance-Beaumont"
		gender := "Feminino"
		if player.Gender == "Feminino" {
			gender = "Masculino"
		}
		if app.Content != nil && len(app.Content.CultureNames) > 0 {
			cultures := make([]string, 0, len(app.Content.CultureNames))
			for culture := range app.Content.CultureNames {
				cultures = append(cultures, culture)
			}
			sort.Strings(cultures)
			culture := cultures[app.PRNG.Intn(len(cultures))]
			names := app.Content.CultureNames[culture]
			firstPool := names.FirstNamesFemale
			if gender == "Masculino" {
				firstPool = names.FirstNamesMale
			}
			if len(firstPool) > 0 && len(names.Surnames) > 0 {
				firstName = firstPool[app.PRNG.Intn(len(firstPool))]
				lastName = names.Surnames[app.PRNG.Intn(len(names.Surnames))]
			}
		}
		spouse := &person.Person{
			ID:             spouseID,
			FirstName:      firstName,
			LastName:       lastName,
			Gender:         gender,
			BirthYear:      player.BirthYear + 1,
			Age:            player.Age - 1,
			CountryID:      player.CountryID,
			FamilyID:       player.FamilyID,
			SpouseID:       player.ID,
			Wealth:         25000000,
			Salary:         250000,
			Health:         94,
			Energy:         95,
			PublicTrust:    80,
			Role:           person.RoleHeir,
			EmployerCorpID: playerCorp.ID,
			PositionTitle:  "Presidência Filantrópica & Cônjuge",
			IsAlive:        true,
			Traits:         []person.Trait{person.TraitDiplomatic, person.TraitCharismatic},
			Biography:      "Parceira dinástica unindo duas linhagens de grande influência.",
		}
		w.People[spouseID] = spouse
		player.SpouseID = spouseID
		playerFam.AddMember(spouseID)

		app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
			"Casamento Dinástico", fmt.Sprintf("%s contraiu matrimônio com %s.", player.FullName(), spouse.FullName()), "Pessoal")
	}

	riskTriggered := false
	if choice.RiskPct > 0 && app.PRNG != nil && app.PRNG.Chance(float64(choice.RiskPct)/100.0) {
		riskTriggered = true
		if player != nil {
			player.PublicTrust -= 6
			if player.PublicTrust < 0 {
				player.PublicTrust = 0
			}
		}
		if playerCorp != nil {
			playerCorp.MarketSentiment -= 10
			if playerCorp.MarketSentiment < 0 {
				playerCorp.MarketSentiment = 0
			}
			cashHit := playerCorp.Cash / 100
			if cashHit > 5_000_000 {
				cashHit = 5_000_000
			}
			playerCorp.Cash -= cashHit
			for i := range playerCorp.Board {
				playerCorp.Board[i].Approval -= 6
				if playerCorp.Board[i].Approval < 0 {
					playerCorp.Board[i].Approval = 0
				}
			}
		}
	}

	eventTitle := w.PendingEvent.Title
	outcome := choice.NarrativeOutcome
	if outcome == "" {
		outcome = choice.Label
	}
	if riskTriggered {
		consequence := choice.RiskConsequence
		if consequence == "" {
			consequence = "a aposta cobrou seu preço em confiança, caixa e apoio do conselho."
		}
		outcome += " RISCO MATERIALIZADO: " + consequence
	}
	w.Archive.AddNews(app.Calendar.String(), "Decisão", eventTitle, outcome, "Hegemon Strategic Review")
	w.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(), eventTitle, outcome, "Decisão")
	sim.RecordEventOutcome(w, int(app.Calendar.TotalWeeks), w.PendingEvent, choice.ID, outcome)
	w.PendingEvent = nil
	return nil
}

// LaunchRDCommand starts an active R&D initiative.
type LaunchRDCommand struct {
	TechID string
}

// StartRDProjectCommand is an alias for LaunchRDCommand.
type StartRDProjectCommand = LaunchRDCommand

func (c LaunchRDCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa do jogador")
	}
	tech, exists := app.World.TechTree.Technologies[c.TechID]
	if !exists {
		return fmt.Errorf("tecnologia %s não encontrada", c.TechID)
	}
	if !app.World.TechTree.CanResearch(c.TechID, corp.UnlockedTechIDs) {
		return fmt.Errorf("pré-requisitos para %s não foram desbloqueados", tech.Name)
	}
	for _, proj := range corp.ActiveRDProjects {
		if proj.TechID == c.TechID {
			return fmt.Errorf("tecnologia %s já está sob pesquisa ativa", tech.Name)
		}
	}
	rdSubsidy := sim.LawTotalsFor(app.World, corp.CountryID).RDSubsidyDelta
	if rdSubsidy > 0.5 {
		rdSubsidy = 0.5
	} else if rdSubsidy < -0.2 {
		rdSubsidy = -0.2
	}
	effectiveCost := int64(float64(tech.Cost) * (1 - rdSubsidy))
	if effectiveCost < 1_000_000 {
		effectiveCost = 1_000_000
	}
	if corp.Cash < effectiveCost/4 {
		return fmt.Errorf("capital insuficiente para iniciar P&D (mínimo de $%dM em caixa)", effectiveCost/4000000)
	}

	weeklyFunding := effectiveCost / int64(tech.DurationWeeks)
	corp.ActiveRDProjects = append(corp.ActiveRDProjects, corporation.RDProject{
		TechID:         tech.ID,
		TechName:       tech.Name,
		SectorID:       tech.SectorID,
		TotalWeeks:     tech.DurationWeeks,
		RemainingWeeks: tech.DurationWeeks,
		WeeklyFunding:  weeklyFunding,
		TotalInvested:  0,
		ProgressPct:    0.0,
	})

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Iniciativa de P&D", fmt.Sprintf("Iniciada pesquisa em %s.", tech.Name), "Tecnologia")
	return nil
}

// BuybackSharesCommand executes an open-market share buyback, extinguishing shares from float and raising remaining stakes.
type BuybackSharesCommand struct {
	Amount int64
}

func (c BuybackSharesCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("reservas de caixa insuficientes para recompra de ações (requerido $%d)", c.Amount)
	}
	if corp.SharePrice <= 0 {
		return fmt.Errorf("preço da ação inválido para recompra")
	}

	sharesRepurchased := int64(float64(c.Amount) / corp.SharePrice)
	if sharesRepurchased <= 0 {
		return fmt.Errorf("montante insuficiente para recomprar ao menos 1 ação inteira")
	}

	source := "Public Float"
	if corp.CapTable[source] < sharesRepurchased {
		if corp.CapTable["Institutional"] >= sharesRepurchased {
			source = "Institutional"
		} else if corp.CapTable[source] > 0 {
			sharesRepurchased = corp.CapTable[source]
		}
	}

	if err := corp.BuybackShares(source, sharesRepurchased, c.Amount); err != nil {
		return err
	}

	player := app.World.GetPlayer()
	newPlayerPct := 0.0
	if player != nil {
		newPlayerPct = corp.GetOwnershipPercentage(player.ID)
	}

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Recompra de Ações (Buyback)",
		fmt.Sprintf("Recompradas %d ações por $%dM. Participação do fundador elevada para %.1f%%.",
			sharesRepurchased, c.Amount/1000000, newPlayerPct), "Corporativo")

	app.World.Archive.AddNews(app.Calendar.String(), "Empresas",
		fmt.Sprintf("%s Conclui Programa de Recompra de $%dM", corp.Name, c.Amount/1000000),
		"A diretoria executiva extinguiu ações em circulação, concentrando a estrutura de capital e sinalizando confiança ao mercado.", "Financial Times")

	return nil
}

// InvestDivisionCommand invests capital to improve division tech, quality, brand, or reach.
type InvestDivisionCommand struct {
	DivisionIndex int
	Amount        int64
	Focus         string // Quality, Tech, Brand, Distribution
}

func (c InvestDivisionCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa do jogador")
	}
	if c.DivisionIndex < 0 || c.DivisionIndex >= len(corp.Divisions) {
		return fmt.Errorf("índice de divisão inválido: %d", c.DivisionIndex)
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("reservas de caixa insuficientes (necessário $%d)", c.Amount)
	}

	div := &corp.Divisions[c.DivisionIndex]
	corp.Cash -= c.Amount

	currentVal := div.QualityRating
	switch c.Focus {
	case "Tech":
		currentVal = div.TechAdvantage
	case "Brand":
		currentVal = div.BrandPower
	case "Distribution", "Reach":
		currentVal = div.DistributionReach
	}

	millions := float64(c.Amount) / 1000000.0
	headroom := (105.0 - currentVal) / 100.0
	if headroom < 0.05 {
		headroom = 0.05
	}
	gain := math.Sqrt(millions) * 2.2 * headroom
	if gain < 0.1 {
		gain = 0.1
	}

	switch c.Focus {
	case "Quality":
		div.QualityRating += gain
		if div.QualityRating > 100 {
			div.QualityRating = 100
		}
	case "Tech":
		div.TechAdvantage += gain
		if div.TechAdvantage > 100 {
			div.TechAdvantage = 100
		}
	case "Brand":
		div.BrandPower += gain
		if div.BrandPower > 100 {
			div.BrandPower = 100
		}
	case "Distribution", "Reach":
		div.DistributionReach += gain
		if div.DistributionReach > 100 {
			div.DistributionReach = 100
		}
	}

	// Every capital program also expands the division's physical ability to
	// serve demand. Distribution is capacity-oriented, but the premium is
	// bounded so that idle capacity is a real liability rather than free value.
	capacityMultiplier := 1.2
	if c.Focus == "Distribution" || c.Focus == "Reach" {
		capacityMultiplier = 2.0
	}
	div.AnnualCapacity += int64(float64(c.Amount) * capacityMultiplier)
	if div.AnnualCapacity < 1_000_000 {
		div.AnnualCapacity = 1_000_000
	}
	sim.RefreshMarketShares(app.World)
	return nil
}

// LobbyGovernmentCommand hires senior lobbying and campaign influence for custom budget.
type LobbyGovernmentCommand struct {
	Amount int64
}

func (c LobbyGovernmentCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("recursos insuficientes para banca de lobbying (necessário $%d)", c.Amount)
	}
	corp.Cash -= c.Amount
	millions := float64(c.Amount) / 1000000.0
	gain := int(math.Sqrt(millions) * 3.5)
	if gain < 1 {
		gain = 1
	}
	corp.GovAccess += gain
	if corp.GovAccess > 100 {
		corp.GovAccess = 100
	}
	return nil
}

// SetPricingStrategyCommand sets pricing strategy on a division.
type SetPricingStrategyCommand struct {
	DivisionIndex int
	Strategy      corporation.PricingStrategy
}

func (c SetPricingStrategyCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if c.DivisionIndex < 0 || c.DivisionIndex >= len(corp.Divisions) {
		return fmt.Errorf("índice de divisão inválido")
	}
	corp.Divisions[c.DivisionIndex].PricingStrategy = c.Strategy
	return nil
}

// IssueDebtCommand secures a corporate credit facility.
type IssueDebtCommand struct {
	Amount       int64
	InterestRate float64
	MaturityWks  int
	CreditorName string
	CreditorID   string
	IsFamily     bool
}

func (c IssueDebtCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}

	if c.Amount <= 0 {
		return fmt.Errorf("valor de empréstimo inválido")
	}

	// 1. Evaluate Current Corporate Credit Rating
	currentRating := corp.EvaluateCreditRating()
	corp.CreditRating = currentRating

	// 2. Commercial Bank Underwriting & Rating Thresholds
	var matchedBank *corporation.BankInstitution
	for _, b := range corporation.AvailableBanks() {
		if b.ID == c.CreditorID || b.Name == c.CreditorName {
			matchedBank = &b
			break
		}
	}

	if matchedBank != nil {
		if corporation.RatingScore(currentRating) < corporation.RatingScore(matchedBank.MinRating) {
			return fmt.Errorf("crédito recusado pelo comitê de risco do %s: rating da empresa '%s' é inferior ao rating mínimo exigido '%s'",
				matchedBank.Name, currentRating, matchedBank.MinRating)
		}
		if c.Amount > matchedBank.MaxLoanCap {
			return fmt.Errorf("o valor solicitado de %s excede o teto operacional máximo do banco %s (%s)",
				formatMoney(c.Amount), matchedBank.Name, formatMoney(matchedBank.MaxLoanCap))
		}
	}

	// 3. Maximum Leverage & Debt Capacity Limit (DSCR / Debt-to-Valuation covenant)
	maxCapacity := corp.MaxBorrowingCapacity()
	if corp.TotalDebt+c.Amount > maxCapacity {
		margin := maxCapacity - corp.TotalDebt
		if margin < 0 {
			margin = 0
		}
		return fmt.Errorf("capacidade de alavancagem bancária esgotada: o teto máximo de endividamento da empresa é de %s (margem restante: %s)",
			formatMoney(maxCapacity), formatMoney(margin))
	}

	// 4. Difficulty Risk Spread
	effectiveRate := c.InterestRate
	if app.World.Campaign != nil {
		diff := app.World.Campaign.Difficulty
		if diff == "Difícil" || diff == "Hard" {
			effectiveRate += 0.020 // +2.0% spread
		} else if diff == "Pesadelo" || diff == "Nightmare" || diff == "Hostile" {
			effectiveRate += 0.040 // +4.0% spread
		}
	}

	creditor := c.CreditorName
	if creditor == "" {
		creditor = "Vanguard Sovereign Bancorp"
	}

	corp.Cash += c.Amount
	corp.DebtFacilities = append(corp.DebtFacilities, corporation.DebtLine{
		ID:            fmt.Sprintf("debt_fac_%d", app.Calendar.TotalWeeks),
		CreditorName:  creditor,
		CreditorID:    c.CreditorID,
		Principal:     c.Amount,
		InterestRate:  effectiveRate,
		MaturityWeeks: c.MaturityWks,
		CreditRating:  currentRating,
		IsFamilyLoan:  c.IsFamily,
	})
	corp.RecalculateDebtTotal()

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Linha de Crédito Subscrita", fmt.Sprintf("Tomado empréstimo de %s com %s a %.2f%% a.a. (Rating: %s).", formatMoney(c.Amount), creditor, effectiveRate*100, currentRating), "Corporativo")
	return nil
}

// BorrowFamilyLoanCommand takes a low-interest loan directly from the dynasty trust fund.
type BorrowFamilyLoanCommand struct {
	Amount int64
}

func (c BorrowFamilyLoanCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	if fam == nil {
		return fmt.Errorf("nenhuma dinastia familiar ativa")
	}
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}

	if c.Amount <= 0 {
		return fmt.Errorf("valor de mútuo inválido")
	}

	if c.Amount > fam.TrustFundCash {
		return fmt.Errorf("o fundo fiduciário familiar possui apenas %s em caixa disponível", formatMoney(fam.TrustFundCash))
	}

	fam.TrustFundCash -= c.Amount
	corp.Cash += c.Amount

	// 2.0% family interest rate
	corp.DebtFacilities = append(corp.DebtFacilities, corporation.DebtLine{
		ID:            fmt.Sprintf("debt_fam_%d", app.Calendar.TotalWeeks),
		CreditorName:  fmt.Sprintf("Fundo Fiduciário da Casa %s", fam.Surname),
		Principal:     c.Amount,
		InterestRate:  0.020,
		MaturityWeeks: 260, // 5 years
		CreditRating:  "AAA (Dinastia)",
		IsFamilyLoan:  true,
	})
	corp.RecalculateDebtTotal()

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Mútuo Familiar Dinástico", fmt.Sprintf("Aporte familiar de %s tomado a juros subsidiados de 2.0%%.", formatMoney(c.Amount)), "Pessoal")
	return nil
}

// DepositFamilyTrustCommand deposits personal or corporate cash into the dynasty fund.
type DepositFamilyTrustCommand struct {
	Amount   int64
	IsPlayer bool
}

func (c DepositFamilyTrustCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	if fam == nil {
		return fmt.Errorf("nenhuma dinastia familiar ativa")
	}
	player := app.World.GetPlayer()
	corp := app.World.GetPlayerCorp()

	if c.IsPlayer {
		if player == nil || player.Wealth < c.Amount {
			return fmt.Errorf("patrimônio pessoal insuficiente")
		}
		player.Wealth -= c.Amount
	} else {
		if corp == nil || corp.Cash < c.Amount {
			return fmt.Errorf("caixa corporativo insuficiente")
		}
		corp.Cash -= c.Amount
	}

	fam.DepositTrustFund(c.Amount)
	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Aporte no Fundo Fiduciário", fmt.Sprintf("Aporte de $%dM depositado no cofre da Casa %s.", c.Amount/1000000, fam.Surname), "Pessoal")
	return nil
}

// RepayDebtCommand pays down principal on outstanding debt.
type RepayDebtCommand struct {
	DebtIndex int
	Amount    int64
}

func (c RepayDebtCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if c.DebtIndex < 0 || c.DebtIndex >= len(corp.DebtFacilities) {
		return fmt.Errorf("índice de dívida inválido")
	}
	fac := &corp.DebtFacilities[c.DebtIndex]
	actualRepay := c.Amount
	if actualRepay > fac.Principal {
		actualRepay = fac.Principal
	}
	if actualRepay <= 0 {
		return fmt.Errorf("valor de amortização inválido")
	}
	if corp.Cash < actualRepay {
		return fmt.Errorf("reservas de caixa insuficientes para amortizar dívida")
	}
	corp.Cash -= actualRepay
	fac.Principal -= actualRepay

	// If family loan repaid, return capital to family trust fund!
	if fac.IsFamilyLoan {
		if fam := app.World.GetPlayerFamily(); fam != nil {
			fam.TrustFundCash += actualRepay
		}
	}

	if fac.Principal <= 0 {
		corp.DebtFacilities = append(corp.DebtFacilities[:c.DebtIndex], corp.DebtFacilities[c.DebtIndex+1:]...)
	}
	corp.RecalculateDebtTotal()
	return nil
}

// ExpandInternationalDivisionCommand establishes a new operational division in a foreign sovereign country.
type ExpandInternationalDivisionCommand struct {
	CountryID string
	SectorID  string
	Name      string
	Capex     int64
}

func (c ExpandInternationalDivisionCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	barrier := sim.LawTotalsFor(app.World, c.CountryID).MarketBarrierDelta
	if barrier > 0.8 {
		barrier = 0.8
	} else if barrier < -0.3 {
		barrier = -0.3
	}
	effectiveCapex := c.Capex + int64(float64(c.Capex)*barrier)
	if effectiveCapex < 1_000_000 {
		effectiveCapex = 1_000_000
	}
	if corp.Cash < effectiveCapex {
		return fmt.Errorf("capital de expansão internacional insuficiente (necessário $%dM)", effectiveCapex/1000000)
	}

	country, exists := app.World.Countries[c.CountryID]
	if !exists {
		return fmt.Errorf("país %s não encontrado", c.CountryID)
	}

	// Check if division already exists in that country and sector
	for _, d := range corp.Divisions {
		if d.CountryID == c.CountryID && d.SectorID == c.SectorID {
			return fmt.Errorf("já existe uma filial operando em %s no setor %s", country.Name, c.SectorID)
		}
	}

	corp.Cash -= effectiveCapex

	divName := c.Name
	if divName == "" {
		divName = fmt.Sprintf("%s %s (%s)", corp.Name, c.SectorID, country.Tag)
	}

	newDiv := corporation.Division{
		ID:                fmt.Sprintf("div_intl_%s_%s_%d", country.Tag, c.SectorID, app.Calendar.TotalWeeks),
		CorpID:            corp.ID,
		Name:              divName,
		SectorID:          c.SectorID,
		CountryID:         c.CountryID,
		Revenue:           0,
		OperatingExpense:  0,
		AnnualCapacity:    c.Capex * 2,
		TrailingRevenue:   c.Capex * 2,
		ProfitMargin:      0.28,
		QualityRating:     float64(corp.TechRating) * 0.9,
		TechAdvantage:     float64(corp.TechRating),
		BrandPower:        float64(corp.BrandRating) * 0.7,
		DistributionReach: 60.0,
		EmployeeCount:     int(c.Capex / 500000),
		PricingStrategy:   corporation.PricingCompetitive,
		Products: []corporation.Product{
			{
				ID:            fmt.Sprintf("prod_intl_%s_%d", country.Tag, app.Calendar.TotalWeeks),
				Name:          fmt.Sprintf("Linha Global %s", country.Tag),
				Category:      c.SectorID,
				Quality:       float64(corp.TechRating),
				UnitCost:      800.0,
				UnitPrice:     1150.0,
				Innovation:    float64(corp.TechRating),
				Reputation:    70.0,
				LifeSpanWeeks: 24,
			},
		},
	}

	corp.AddDivision(newDiv)
	corp.RecalculateValuation()
	sim.RefreshMarketShares(app.World)

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Mundialização Corporativa", fmt.Sprintf("Fundada nova filial internacional em %s no setor de %s.", country.Name, c.SectorID), "Corporativo")
	app.World.Archive.AddNews(app.Calendar.String(), "Empresas",
		fmt.Sprintf("%s Expande Operações para %s", corp.Name, country.Name),
		"Investimento direto estrangeiro inaugurando novas instalações fabris.", "Gazeta Financeira Global")

	return nil
}

// SubmitTenderBidCommand commits resources to a scored public procurement proposal.
type SubmitTenderBidCommand struct {
	TenderID string
	Strategy politics.BidStrategy
}

func (c SubmitTenderBidCommand) Execute(application *App) error {
	corp := application.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	var tender *politics.GovTender
	for i := range application.World.GovTenders {
		if application.World.GovTenders[i].ID == c.TenderID {
			tender = &application.World.GovTenders[i]
			break
		}
	}
	if tender == nil {
		return fmt.Errorf("licitação %s não encontrada", c.TenderID)
	}
	if tender.Status != politics.TenderOpen || application.Calendar.TotalWeeks >= tender.DeadlineWeek {
		return fmt.Errorf("prazo desta licitação já foi encerrado")
	}
	if tender.PlayerBid != nil {
		return fmt.Errorf("já existe uma proposta vinculante protocolada nesta licitação")
	}

	strategy := c.Strategy
	priceFactor, preparationFactor, techBoost := 0.92, 0.01, 8
	switch strategy {
	case politics.BidLean:
		priceFactor, preparationFactor, techBoost = 0.78, 0.005, 1
	case politics.BidPremium:
		priceFactor, preparationFactor, techBoost = 1.08, 0.02, 15
	default:
		strategy = politics.BidBalanced
	}
	preparationSpend := int64(float64(tender.AnnualBudget) * preparationFactor)
	if preparationSpend < 250000 {
		preparationSpend = 250000
	}
	if corp.Cash < preparationSpend {
		return fmt.Errorf("caixa insuficiente para preparar a proposta: necessário %d", preparationSpend)
	}
	corp.Cash -= preparationSpend
	tender.PlayerBid = &politics.TenderBid{
		CorpID: corp.ID, Strategy: strategy,
		AnnualPrice:      int64(float64(tender.AnnualBudget) * priceFactor),
		PreparationSpend: preparationSpend,
		TechnicalOffer:   min(100, corp.TechRating+techBoost),
		SubmittedWeek:    application.Calendar.TotalWeeks,
	}
	application.World.Archive.AddChronicle(application.Calendar.Year, application.Calendar.Week, application.Calendar.String(),
		"Proposta em Licitação Pública",
		fmt.Sprintf("%s protocolou proposta %s para %s, investindo %d em engenharia, compliance e documentação.", corp.Name, strategy, tender.Title, preparationSpend),
		"Política")
	return nil
}

// SetIntelBudgetCommand adjusts the weekly intelligence budget through the
// command layer so that state changes are validated and save-consistent.
type SetIntelBudgetCommand struct {
	WeeklyBudget int64
}

func (c SetIntelBudgetCommand) Execute(app *App) error {
	agency := app.World.GetPlayerIntel()
	if agency == nil {
		return fmt.Errorf("nenhum aparelho de inteligência ativo")
	}
	budget := c.WeeklyBudget
	if budget < 500_000 {
		budget = 500_000
	}
	if budget > 100_000_000 {
		budget = 100_000_000
	}
	agency.WeeklyBudget = budget
	return nil
}

// SetIntelAllocationCommand redistributes the five intelligence pillars.
type SetIntelAllocationCommand struct {
	Preset string
}

func (c SetIntelAllocationCommand) Execute(app *App) error {
	agency := app.World.GetPlayerIntel()
	if agency == nil {
		return fmt.Errorf("nenhum aparelho de inteligência ativo")
	}
	switch c.Preset {
	case "political":
		agency.Allocation = intelligence.AgencyAllocation{GovRegulatory: 40, CompetitorCorp: 15, MacroEconomic: 15, TechDiscovery: 10, CounterIntel: 20}
	case "market":
		agency.Allocation = intelligence.AgencyAllocation{GovRegulatory: 10, CompetitorCorp: 45, MacroEconomic: 25, TechDiscovery: 10, CounterIntel: 10}
	case "tech":
		agency.Allocation = intelligence.AgencyAllocation{GovRegulatory: 10, CompetitorCorp: 15, MacroEconomic: 10, TechDiscovery: 45, CounterIntel: 20}
	case "counter":
		agency.Allocation = intelligence.AgencyAllocation{GovRegulatory: 10, CompetitorCorp: 10, MacroEconomic: 10, TechDiscovery: 15, CounterIntel: 55}
	default:
		agency.Allocation = intelligence.DefaultAllocation()
	}
	return nil
}

// HardenCorporateSecurityCommand raises the security rating that gates data
// breaches, procurement scoring and defense against espionage.
type HardenCorporateSecurityCommand struct {
	Amount int64
}

func (c HardenCorporateSecurityCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if c.Amount < 1_000_000 {
		return fmt.Errorf("investimento mínimo de segurança é $1M")
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("caixa insuficiente para o programa de segurança")
	}
	corp.Cash -= c.Amount
	gain := math.Sqrt(float64(c.Amount)/1_000_000.0) * 3.0
	corp.SecurityRating += int(gain)
	if corp.SecurityRating > 100 {
		corp.SecurityRating = 100
	}
	app.World.Archive.AddNews(app.Calendar.String(), "Segurança Corporativa",
		fmt.Sprintf("%s Reforça Contrainteligência e Defesa Cibernética", corp.Name),
		"Novos protocolos, auditoria de acessos e redundância reduzem a superfície de ataque do grupo.",
		"Sentinel Intelligence Review")
	return nil
}

// BuildCorporateBrandCommand raises the corporate brand multiple used in
// valuation, market power and institutional demand.
type BuildCorporateBrandCommand struct {
	Amount int64
}

func (c BuildCorporateBrandCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if c.Amount < 1_000_000 {
		return fmt.Errorf("investimento mínimo de marca é $1M")
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("caixa insuficiente para a campanha de marca")
	}
	corp.Cash -= c.Amount
	gain := math.Sqrt(float64(c.Amount)/1_000_000.0) * 2.5
	corp.BrandRating += int(gain)
	if corp.BrandRating > 100 {
		corp.BrandRating = 100
	}
	app.World.Archive.AddNews(app.Calendar.String(), "Marketing & Reputação",
		fmt.Sprintf("%s Lança Campanha Global de Marca", corp.Name),
		"Posicionamento institucional, patrocínios e reputação de produto elevam o múltiplo da companhia.",
		"Global Brand Review")
	return nil
}

// LaunchIntelOpCommand begins a covert intelligence operation.
type LaunchIntelOpCommand struct {
	Type       intelligence.OperationType
	TargetID   string
	TargetName string
}

func (c LaunchIntelOpCommand) Execute(app *App) error {
	agency := app.World.GetPlayerIntel()
	if agency == nil {
		return fmt.Errorf("nenhum departamento de inteligência ativo")
	}
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}

	tName := c.TargetName
	if tName == "" {
		if tCorp, ok := app.World.Corporations[c.TargetID]; ok {
			tName = tCorp.Name
		} else if tCtry, ok := app.World.Countries[c.TargetID]; ok {
			tName = tCtry.Name
		} else {
			tName = c.TargetID
		}
	}

	op := intelligence.IntelOperation{
		ID:            fmt.Sprintf("op_%d_%s", app.Calendar.TotalWeeks, c.TargetID),
		CorpID:        corp.ID,
		Type:          c.Type,
		TargetID:      c.TargetID,
		TargetName:    tName,
		WeeklyCost:    250000,
		ProgressWeeks: 0,
		DurationWeeks: 12,
		SuccessRate:   75,
		ExposureRisk:  20,
		IsComplete:    false,
	}

	// Every operation has its own risk/reward profile and relies on a
	// different intelligence pillar.
	allocation := agency.Allocation
	switch c.Type {
	case intelligence.OpIndustrialEspionage:
		op.DurationWeeks, op.WeeklyCost, op.SuccessRate, op.ExposureRisk = 10, 500_000, 70, 30
		op.SuccessRate += allocation.CompetitorCorp / 10
	case intelligence.OpCyberSabotage:
		op.DurationWeeks, op.WeeklyCost, op.SuccessRate, op.ExposureRisk = 6, 700_000, 60, 40
		op.SuccessRate += allocation.TechDiscovery / 10
	case intelligence.OpExecutiveBlackmail:
		op.DurationWeeks, op.WeeklyCost, op.SuccessRate, op.ExposureRisk = 8, 400_000, 65, 35
		op.SuccessRate += allocation.GovRegulatory / 10
	case intelligence.OpFinancialForensics:
		op.DurationWeeks, op.WeeklyCost, op.SuccessRate, op.ExposureRisk = 9, 300_000, 80, 18
		op.SuccessRate += allocation.MacroEconomic / 10
	case intelligence.OpCounterIntelAudit:
		op.DurationWeeks, op.WeeklyCost, op.SuccessRate, op.ExposureRisk = 5, 200_000, 85, 5
		op.SuccessRate += allocation.CounterIntel / 10
	case intelligence.OpRegulatorySurveillance:
		op.DurationWeeks, op.WeeklyCost, op.SuccessRate, op.ExposureRisk = 7, 250_000, 78, 12
		op.SuccessRate += allocation.GovRegulatory / 10
	case intelligence.OpDisinformation:
		op.DurationWeeks, op.WeeklyCost, op.SuccessRate, op.ExposureRisk = 6, 350_000, 68, 30
		op.SuccessRate += allocation.CompetitorCorp / 10
	}
	op.ExposureRisk -= allocation.CounterIntel / 8
	if op.ExposureRisk < 3 {
		op.ExposureRisk = 3
	}
	if op.SuccessRate > 95 {
		op.SuccessRate = 95
	}
	agency.ActiveOperations = append(agency.ActiveOperations, op)
	return nil
}

// UpdateSuccessionWillCommand updates the dynasty inheritance will.
type UpdateSuccessionWillCommand struct {
	Will family.SuccessionWill
}

func (c UpdateSuccessionWillCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	if fam == nil {
		return fmt.Errorf("nenhuma dinastia familiar ativa")
	}
	fam.Will = c.Will
	return nil
}

// ResolveSituationOptionCommand executes a strategic choice on an active situation.
type ResolveSituationOptionCommand struct {
	SituationID string
	OptionID    string
}

func (c ResolveSituationOptionCommand) Execute(app *App) error {
	w := app.World
	sit, exists := w.ActiveSituations[c.SituationID]
	if !exists {
		if w.PendingSituation != nil && w.PendingSituation.ID == c.SituationID {
			sit = w.PendingSituation
		} else {
			return fmt.Errorf("situação %s não encontrada", c.SituationID)
		}
	}

	var chosenOption *situation.SituationOption
	for i := range sit.Options {
		if sit.Options[i].ID == c.OptionID {
			chosenOption = &sit.Options[i]
			break
		}
	}
	if chosenOption == nil {
		return fmt.Errorf("opção %s não encontrada na situação", c.OptionID)
	}

	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()
	playerFam := w.GetPlayerFamily()

	// Requirements are real gates, not decorative copy.
	var availableCash int64
	if player != nil {
		availableCash += player.Wealth
	}
	if playerCorp != nil {
		availableCash += playerCorp.Cash
	}
	if chosenOption.MinCash > 0 && availableCash < chosenOption.MinCash {
		return fmt.Errorf("requisito não atendido: caixa disponível insuficiente (necessário $%d)", chosenOption.MinCash)
	}
	if chosenOption.MinGovAccess > 0 && (playerCorp == nil || playerCorp.GovAccess < chosenOption.MinGovAccess) {
		return fmt.Errorf("requisito não atendido: acesso governamental mínimo %d", chosenOption.MinGovAccess)
	}
	if chosenOption.MinPrestige > 0 && (playerFam == nil || playerFam.Prestige < chosenOption.MinPrestige) {
		return fmt.Errorf("requisito não atendido: prestígio dinástico mínimo %d", chosenOption.MinPrestige)
	}
	if chosenOption.MinCounterIntel > 0 && (playerCorp == nil || playerCorp.CounterIntelRating < chosenOption.MinCounterIntel) {
		return fmt.Errorf("requisito não atendido: contrainteligência mínima %d", chosenOption.MinCounterIntel)
	}
	familyCash := int64(0)
	if playerFam != nil {
		familyCash = playerFam.TrustFundCash + playerFam.SlushFundCash
	}
	if chosenOption.MinFamilyCash > 0 && familyCash < chosenOption.MinFamilyCash {
		return fmt.Errorf("requisito não atendido: caixa familiar disponível insuficiente (necessário $%d)", chosenOption.MinFamilyCash)
	}
	if chosenOption.MinSlushFund > 0 && (playerFam == nil || playerFam.SlushFundCash < chosenOption.MinSlushFund) {
		return fmt.Errorf("requisito não atendido: caixa dois insuficiente")
	}

	eff := chosenOption.Effects

	// Cost verification & deduction
	if eff.Cost > 0 {
		if player != nil && player.Wealth >= eff.Cost {
			player.Wealth -= eff.Cost
		} else if playerCorp != nil && playerCorp.Cash >= eff.Cost {
			playerCorp.Cash -= eff.Cost
		} else {
			return fmt.Errorf("recursos insuficientes para custear esta decisão (necessário $%d)", eff.Cost)
		}
	}

	if eff.CashGain > 0 && playerCorp != nil {
		playerCorp.Cash += eff.CashGain
	}
	if eff.TechBonus > 0 && playerCorp != nil {
		playerCorp.TechRating += eff.TechBonus
		if playerCorp.TechRating > 100 {
			playerCorp.TechRating = 100
		}
	}
	if eff.GovAccessDelta != 0 && playerCorp != nil {
		playerCorp.GovAccess += eff.GovAccessDelta
		if playerCorp.GovAccess > 100 {
			playerCorp.GovAccess = 100
		} else if playerCorp.GovAccess < 0 {
			playerCorp.GovAccess = 0
		}
	}
	if eff.PublicTrustDelta != 0 && player != nil {
		player.PublicTrust += eff.PublicTrustDelta
		if player.PublicTrust > 100 {
			player.PublicTrust = 100
		} else if player.PublicTrust < 0 {
			player.PublicTrust = 0
		}
		if playerCorp != nil {
			playerCorp.PublicTrust += eff.PublicTrustDelta
			if playerCorp.PublicTrust > 100 {
				playerCorp.PublicTrust = 100
			} else if playerCorp.PublicTrust < 0 {
				playerCorp.PublicTrust = 0
			}
		}
	}
	if eff.BoardApprovalDelta != 0 && playerCorp != nil {
		for i := range playerCorp.Board {
			playerCorp.Board[i].Approval += eff.BoardApprovalDelta
			if playerCorp.Board[i].Approval > 100 {
				playerCorp.Board[i].Approval = 100
			} else if playerCorp.Board[i].Approval < 0 {
				playerCorp.Board[i].Approval = 0
			}
		}
	}
	if eff.PrestigeDelta != 0 && playerFam != nil {
		playerFam.Prestige += eff.PrestigeDelta
		if playerFam.Prestige > 100 {
			playerFam.Prestige = 100
		} else if playerFam.Prestige < 0 {
			playerFam.Prestige = 0
		}
	}
	if eff.MarginDelta != 0 && playerCorp != nil {
		for i := range playerCorp.Divisions {
			playerCorp.Divisions[i].ProfitMargin += eff.MarginDelta
			if playerCorp.Divisions[i].ProfitMargin < 0.05 {
				playerCorp.Divisions[i].ProfitMargin = 0.05
			}
		}
	}
	if eff.StartupName != "" {
		incorporateStartup(app, eff.StartupName, eff.StartupSector, eff.StartupCapacity, eff.StartupFounder)
	}
	if eff.AcquireDivisionID != "" && playerCorp != nil {
		// A division is physically unique: transfer ownership, do not clone it.
		corpIDs := make([]string, 0, len(w.Corporations))
		for id := range w.Corporations {
			corpIDs = append(corpIDs, id)
		}
		sort.Strings(corpIDs)
		for _, sellerID := range corpIDs {
			seller := w.Corporations[sellerID]
			if seller == nil || seller.ID == playerCorp.ID {
				continue
			}
			if div, ok := seller.RemoveDivisionByID(eff.AcquireDivisionID); ok {
				div.CorpID = playerCorp.ID
				playerCorp.AddDivision(div)
				sim.RefreshMarketShares(w)
				break
			}
		}
	}
	if eff.TargetTrustDelta != 0 || eff.TriggerMemoryType != "" {
		for _, actor := range sit.Actors {
			if actor.PersonID == "" {
				continue
			}
			target := w.People[actor.PersonID]
			if target == nil || player == nil {
				continue
			}
			if rel := w.RelGraph.GetRelationship(player.ID, target.ID); rel != nil {
				if eff.TargetTrustDelta != 0 {
					rel.Trust += eff.TargetTrustDelta
				}
				if eff.TargetRivalryDelta != 0 {
					rel.Rivalry += eff.TargetRivalryDelta
				}
				rel.Clamp()
			}
			if eff.TriggerMemoryType != "" {
				target.AddMemory(person.MemoryFact{
					ID:            fmt.Sprintf("mem_sit_%s_%d", sit.ID, app.Calendar.TotalWeeks),
					Type:          person.MemoryType(eff.TriggerMemoryType),
					Description:   fmt.Sprintf("Consequência de %s: %s", sit.Title, chosenOption.NarrativeOutcome),
					Year:          app.Calendar.Year,
					Week:          app.Calendar.Week,
					WithPersonID:  player.ID,
					ImpactTrust:   eff.TargetTrustDelta,
					ImpactRivalry: eff.TargetRivalryDelta,
				})
			}
			break
		}
	}
	if eff.HirePersonID != "" && playerCorp != nil {
		if hire := w.People[eff.HirePersonID]; hire != nil {
			hire.EmployerCorpID = playerCorp.ID
			hire.Role = person.RoleCEO
			if hire.Contract == nil {
				hire.Contract = &person.EmploymentContract{
					CorpID:         playerCorp.ID,
					AnnualSalary:   hire.Salary,
					RemainingWeeks: 156,
					Morale:         70,
				}
			}
		}
	}
	if eff.FirePersonID != "" {
		if fired := w.People[eff.FirePersonID]; fired != nil {
			fired.EmployerCorpID = ""
			fired.Contract = nil
			fired.Role = person.RoleUnemployed
			fired.AddMemory(person.MemoryFact{
				ID:          fmt.Sprintf("mem_fire_%s_%d", fired.ID, app.Calendar.TotalWeeks),
				Type:        person.MemoryFired,
				Description: fmt.Sprintf("Demitido durante %s.", sit.Title),
				Year:        app.Calendar.Year,
				Week:        app.Calendar.Week,
				WithPersonID: func() string {
					if player != nil {
						return player.ID
					}
					return ""
				}(),
			})
		}
	}
	if eff.CounterIntelGain > 0 && playerCorp != nil {
		playerCorp.CounterIntelRating += eff.CounterIntelGain
		if playerCorp.CounterIntelRating > 100 {
			playerCorp.CounterIntelRating = 100
		}
	}
	if eff.HealthDelta != 0 && player != nil {
		player.Health += eff.HealthDelta
		if player.Health > 100 {
			player.Health = 100
		} else if player.Health < 0 {
			player.Health = 0
		}
	}
	if eff.DebtDelta != 0 && playerCorp != nil {
		if eff.DebtDelta > 0 {
			playerCorp.DebtFacilities = append(playerCorp.DebtFacilities, corporation.DebtLine{ID: fmt.Sprintf("debt_situation_%d", app.Calendar.TotalWeeks), CreditorName: "Linha Emergencial de Situação", Principal: eff.DebtDelta, InterestRate: 0.11, MaturityWeeks: 104, CreditRating: "Emergency"})
		} else {
			remainingReduction := -eff.DebtDelta
			for i := range playerCorp.DebtFacilities {
				reduction := remainingReduction
				if reduction > playerCorp.DebtFacilities[i].Principal {
					reduction = playerCorp.DebtFacilities[i].Principal
				}
				playerCorp.DebtFacilities[i].Principal -= reduction
				remainingReduction -= reduction
				if remainingReduction <= 0 {
					break
				}
			}
		}
		playerCorp.RecalculateDebtTotal()
	}
	if eff.CapacityBoostPct > 0 && playerCorp != nil {
		// Physical capacity is a conserved, causal lever: it expands output and
		// therefore market power, but never writes market share directly.
		for i := range playerCorp.Divisions {
			div := &playerCorp.Divisions[i]
			boost := int64(float64(div.AnnualCapacity) * eff.CapacityBoostPct)
			if boost < 1 {
				boost = 1
			}
			div.AnnualCapacity += boost
		}
	}
	if eff.RegulatoryRiskDelta != 0 {
		w.InsiderTradingRisk -= int(eff.RegulatoryRiskDelta * 100)
		if w.InsiderTradingRisk < 0 {
			w.InsiderTradingRisk = 0
		} else if w.InsiderTradingRisk > 100 {
			w.InsiderTradingRisk = 100
		}
	}
	if eff.IntelRisk != 0 {
		w.InsiderTradingRisk += eff.IntelRisk
		if w.InsiderTradingRisk < 0 {
			w.InsiderTradingRisk = 0
		} else if w.InsiderTradingRisk > 100 {
			w.InsiderTradingRisk = 100
		}
	}
	if eff.SupplyResilienceGain != 0 && playerCorp != nil {
		for i := range playerCorp.Divisions {
			playerCorp.Divisions[i].SupplyRisk -= float64(eff.SupplyResilienceGain)
			if playerCorp.Divisions[i].SupplyRisk < 0 {
				playerCorp.Divisions[i].SupplyRisk = 0
			}
		}
	}
	if eff.PlayerSharesGain > 0 && playerCorp != nil && player != nil && eff.PlayerSharesGain < 1 {
		shares := int64(float64(playerCorp.TotalShares) * eff.PlayerSharesGain)
		if shares > 0 {
			_ = playerCorp.TransferShares("Public Float", player.ID, shares)
		}
	}
	if eff.FamilyCashDelta != 0 && playerFam != nil {
		if eff.FamilyCashDelta > 0 {
			playerFam.TrustFundCash += eff.FamilyCashDelta
		} else {
			need := -eff.FamilyCashDelta
			fromSlush := need
			if fromSlush > playerFam.SlushFundCash {
				fromSlush = playerFam.SlushFundCash
			}
			playerFam.SlushFundCash -= fromSlush
			need -= fromSlush
			if need > playerFam.TrustFundCash {
				return fmt.Errorf("caixa familiar insuficiente para a reparação")
			}
			playerFam.TrustFundCash -= need
		}
	}
	if eff.SlushFundDelta != 0 && playerFam != nil {
		if eff.SlushFundDelta < 0 && playerFam.SlushFundCash < -eff.SlushFundDelta {
			return fmt.Errorf("caixa dois insuficiente para esta operação")
		}
		playerFam.SlushFundCash += eff.SlushFundDelta
		if playerFam.SlushFundCash < 0 {
			playerFam.SlushFundCash = 0
		}
	}
	if eff.RelatedPartyRiskDelta != 0 {
		w.RelatedPartyRisk += eff.RelatedPartyRiskDelta
		if w.RelatedPartyRisk < 0 {
			w.RelatedPartyRisk = 0
		} else if w.RelatedPartyRisk > 100 {
			w.RelatedPartyRisk = 100
		}
	}
	if eff.ForcePlayerResign && playerCorp != nil {
		if successor := sim.VacateCEOSpot(w, &app.Calendar, playerCorp.ID, sit.Title); successor == nil {
			return fmt.Errorf("o conselho não aceitou a renúncia")
		}
	}
	if eff.MALeverageGain != 0 && playerCorp != nil {
		playerCorp.MAEdge += eff.MALeverageGain
		if playerCorp.MAEdge > 100 {
			playerCorp.MAEdge = 100
		}
	}
	if eff.ContractRevenueGain > 0 && playerCorp != nil {
		annual := eff.ContractRevenueGain / 3
		if annual < 1 {
			annual = eff.ContractRevenueGain
		}
		sector := "public"
		if len(playerCorp.Divisions) > 0 {
			sector = playerCorp.Divisions[0].SectorID
		}
		w.GovContracts = append(w.GovContracts, politics.GovContract{
			ID:             fmt.Sprintf("gov_contract_situation_%d", app.Calendar.TotalWeeks),
			Title:          "Contrato estratégico de situação",
			SectorID:       sector,
			CountryID:      playerCorp.CountryID,
			AnnualValue:    annual,
			WinnerCorpID:   playerCorp.ID,
			RemainingYears: 3,
		})
	}
	if eff.DiluteRivalPct > 0 && playerCorp != nil && eff.StockTransferFrom != "" && eff.DiluteRivalPct < 1 {
		rivalShares := playerCorp.CapTable[eff.StockTransferFrom]
		otherTotal := playerCorp.TotalShares - rivalShares
		if rivalShares > 0 && otherTotal > 0 {
			newShares := int64(float64(playerCorp.TotalShares) * (eff.DiluteRivalPct / (1 - eff.DiluteRivalPct)))
			if newShares > 0 {
				// Rights issue: every holder except the raider receives new
				// shares pro rata, so the raider is the only diluted party.
				holders := make([]string, 0, len(playerCorp.CapTable))
				for holder := range playerCorp.CapTable {
					if holder != eff.StockTransferFrom {
						holders = append(holders, holder)
					}
				}
				sort.Strings(holders)
				var allocated int64
				for _, holder := range holders {
					add := int64(float64(newShares) * float64(playerCorp.CapTable[holder]) / float64(otherTotal))
					playerCorp.CapTable[holder] += add
					allocated += add
				}
				if remainder := newShares - allocated; remainder > 0 {
					playerCorp.CapTable["Public Float"] += remainder
				}
				playerCorp.TotalShares += newShares
			}
			playerCorp.PoisonPillActive = true
		}
	}
	if eff.DilutePlayerPct > 0 && playerCorp != nil && eff.DilutePlayerPct < 1 {
		newTotal := int64(float64(playerCorp.TotalShares) / (1 - eff.DilutePlayerPct))
		if newShares := newTotal - playerCorp.TotalShares; newShares > 0 {
			capital := int64(float64(newShares) * playerCorp.SharePrice * 0.95)
			_ = playerCorp.IssueNewShares("Public Float", newShares, capital)
		}
	}
	if eff.OustCEO && playerCorp != nil {
		playerCorp.CEO_ID = eff.NewCEO_ID
		if player != nil {
			player.Role = person.RoleRetired
			player.PositionTitle = "Acionista e patriarca afastado da gestão"
		}
	}
	if eff.StockTransferShares > 0 && eff.TargetCorpID != "" {
		if target := w.Corporations[eff.TargetCorpID]; target != nil {
			_ = target.TransferShares(eff.StockTransferFrom, eff.StockTransferTo, eff.StockTransferShares)
		}
	}

	riskTriggered := chosenOption.RiskPct > 0 && app.PRNG != nil && app.PRNG.Chance(float64(chosenOption.RiskPct)/100.0)
	if riskTriggered {
		re := chosenOption.RiskEffects
		if re == (situation.SituationRiskEffects{}) {
			// Backward-compatible fallback: scale with the option's own risk.
			re.PublicTrustDelta = -(4 + chosenOption.RiskPct/6)
			re.BoardDelta = -(3 + chosenOption.RiskPct/8)
			re.InsiderRisk = chosenOption.RiskPct / 6
			if playerCorp != nil {
				re.CashCost = int64(float64(playerCorp.Cash) * float64(chosenOption.RiskPct) / 5000.0)
				if re.CashCost > 5_000_000 {
					re.CashCost = 5_000_000
				}
			}
		}
		if re.CashCost > 0 {
			if player != nil && player.Wealth >= re.CashCost {
				player.Wealth -= re.CashCost
			} else if playerCorp != nil {
				playerCorp.Cash -= re.CashCost
			}
		}
		if re.PublicTrustDelta != 0 {
			if player != nil {
				player.PublicTrust += re.PublicTrustDelta
				if player.PublicTrust < 0 {
					player.PublicTrust = 0
				} else if player.PublicTrust > 100 {
					player.PublicTrust = 100
				}
			}
			if playerCorp != nil {
				playerCorp.PublicTrust += re.PublicTrustDelta
				if playerCorp.PublicTrust < 0 {
					playerCorp.PublicTrust = 0
				} else if playerCorp.PublicTrust > 100 {
					playerCorp.PublicTrust = 100
				}
			}
		}
		if re.BoardDelta != 0 && playerCorp != nil {
			for i := range playerCorp.Board {
				playerCorp.Board[i].Approval += re.BoardDelta
				if playerCorp.Board[i].Approval < 0 {
					playerCorp.Board[i].Approval = 0
				} else if playerCorp.Board[i].Approval > 100 {
					playerCorp.Board[i].Approval = 100
				}
			}
		}
		if re.PrestigeDelta != 0 && playerFam != nil {
			playerFam.Prestige += re.PrestigeDelta
			if playerFam.Prestige < 0 {
				playerFam.Prestige = 0
			} else if playerFam.Prestige > 100 {
				playerFam.Prestige = 100
			}
		}
		if re.InsiderRisk != 0 && playerCorp != nil {
			w.InsiderTradingRisk += re.InsiderRisk
			if w.InsiderTradingRisk < 0 {
				w.InsiderTradingRisk = 0
			} else if w.InsiderTradingRisk > 100 {
				w.InsiderTradingRisk = 100
			}
		}
		if re.SecurityDelta != 0 && playerCorp != nil {
			playerCorp.SecurityRating += re.SecurityDelta
			if playerCorp.SecurityRating < 0 {
				playerCorp.SecurityRating = 0
			} else if playerCorp.SecurityRating > 100 {
				playerCorp.SecurityRating = 100
			}
		}
		if re.RelatedPartyRisk != 0 {
			w.RelatedPartyRisk += re.RelatedPartyRisk
			if w.RelatedPartyRisk < 0 {
				w.RelatedPartyRisk = 0
			} else if w.RelatedPartyRisk > 100 {
				w.RelatedPartyRisk = 100
			}
		}
		if re.ForceResign && playerCorp != nil {
			sim.VacateCEOSpot(w, &app.Calendar, playerCorp.ID, "risco materializado em auditoria de governança")
		}
		if re.StartCriminalCase {
			sim.OpenCriminalCase(w, &app.Calendar, "Suborno de auditor e obstrução de investigação")
		}
	}

	// Mark resolved
	sit.SelectedOptionID = c.OptionID
	sit.IsResolved = true
	sit.ResolutionSummary = chosenOption.NarrativeOutcome
	if riskTriggered {
		consequence := chosenOption.RiskConsequence
		if consequence == "" {
			consequence = "o custo da aposta recaiu sobre confiança, caixa e coesão do conselho."
		}
		sit.ResolutionSummary += " RISCO MATERIALIZADO: " + consequence
	}
	w.ResolvedSituations = append(w.ResolvedSituations, sit)
	if len(w.ResolvedSituations) > 40 {
		w.ResolvedSituations = w.ResolvedSituations[len(w.ResolvedSituations)-40:]
	}
	delete(w.ActiveSituations, sit.ID)
	w.PendingSituation = nil

	// Persist the consequence chain: refusing the startup must have a follow-up.
	triggerType := chosenOption.Effects.TriggerSituationType
	if triggerType == "" {
		triggerType = sit.NextTriggerType
	}
	if triggerType != "" {
		delay := chosenOption.DelayWeeks
		if delay <= 0 {
			delay = sit.NextTriggerDelay
		}
		sim.ScheduleTrigger(w, int(app.Calendar.TotalWeeks), triggerType, sit.ID, c.OptionID, delay, sit.Title, "", "")
	}
	sim.RecordSituation(w, int(app.Calendar.TotalWeeks), sit, c.OptionID, false)
	sim.AdvanceArc(w, &app.Calendar, app.Content, sit, c.OptionID)

	w.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		sit.Title, sit.ResolutionSummary, sit.Category)
	w.Archive.AddNews(app.Calendar.String(), sit.Category,
		fmt.Sprintf("Resolução Estratégica: %s", sit.Title),
		sit.ResolutionSummary, "Gazeta Estratégica")

	return nil
}

// StartMeetingCommand initializes a bilateral meeting modal.
type StartMeetingCommand struct {
	TargetPersonID string
}

func (c StartMeetingCommand) Execute(app *App) error {
	m := sim.GenerateMeeting(app.World, c.TargetPersonID)
	if m == nil {
		return fmt.Errorf("não foi possível agendar reunião com %s", c.TargetPersonID)
	}
	app.World.PendingMeeting = m
	return nil
}

// ResolveMeetingCommand executes the chosen agenda topics of a meeting.
type ResolveMeetingCommand struct {
	SelectedTopicIDs []string
}

func (c ResolveMeetingCommand) Execute(app *App) error {
	m := app.World.PendingMeeting
	if m == nil {
		return fmt.Errorf("nenhuma reunião ativa pendente")
	}
	m.SelectedTopicIDs = c.SelectedTopicIDs
	if err := sim.ExecuteMeeting(app.World, m, &app.Calendar, app.PRNG); err != nil {
		return err
	}
	app.World.PendingMeeting = nil
	return nil
}

// ProposeBoardActionCommand submits a formal strategic proposal to the Board of Directors.
type ProposeBoardActionCommand struct {
	Type     corporation.BoardProposalType
	TargetID string
	Amount   int64
	Details  string
}

func (c ProposeBoardActionCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa do jogador")
	}

	prop := corporation.BoardProposal{
		ID:              fmt.Sprintf("prop_%d", app.Calendar.TotalWeeks),
		Type:            c.Type,
		Title:           string(c.Type),
		Description:     c.Details,
		Cost:            c.Amount,
		ExpectedBenefit: "Crescimento de valor e fortalecimento da posição competitiva.",
		TargetID:        c.TargetID,
	}

	corp.EvaluateBoardProposal(&prop)
	app.World.PendingBoardVote = &prop

	if prop.Passed {
		switch prop.Type {
		case corporation.ProposalIPO:
			// A board-approved IPO is a primary offering, not a cash grant.
			issuable := int64(float64(corp.TotalShares) * (0.25 / 0.75))
			if issuable < 1 {
				issuable = 1
			}
			corp.IsPubliclyTraded = true
			raise := int64(float64(issuable) * corp.SharePrice * 0.92)
			_ = corp.IssueNewShares("Public Float", issuable, raise)
			app.World.Archive.AddNews(app.Calendar.String(), "Empresas",
				fmt.Sprintf("%s Realiza IPO Histórico na Bolsa de Valores", corp.Name),
				fmt.Sprintf("Abertura de capital captou $%dM com forte demanda de investidores globais.", raise/1_000_000), "Financial Times")
		case corporation.ProposalLargeAcquisition:
			if corp.Cash >= c.Amount {
				if targetCorp, ok := app.World.Corporations[c.TargetID]; ok && len(targetCorp.Divisions) > 0 {
					if div, found := targetCorp.RemoveDivisionByID(targetCorp.Divisions[0].ID); found {
						corp.Cash -= c.Amount
						targetCorp.Cash += c.Amount
						div.CorpID = corp.ID
						corp.AddDivision(div)
					}
				}
			}
		case corporation.ProposalDividendChange:
			corp.DividendPayoutPct = 0.25
		}
		app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
			"Resolução do Conselho Aprovada", fmt.Sprintf("Aprovada a proposta de %s por %.1f%% dos votos.", prop.Title, prop.TotalWeightFor), "Corporativo")
	} else {
		app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
			"Resolução do Conselho Rejeitada", fmt.Sprintf("Conselho rejeitou a proposta de %s (Apenas %.1f%% a favor).", prop.Title, prop.TotalWeightFor), "Corporativo")
	}

	return nil
}

// LaunchBoardCoupCommand launches a proxy fight to remove the incumbent CEO.
// It is available to executives, board members and 10%+ shareholders.
type LaunchBoardCoupCommand struct{}

func (c LaunchBoardCoupCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	player := app.World.GetPlayer()
	if corp == nil || player == nil {
		return fmt.Errorf("nenhuma corporação ou protagonista ativo")
	}
	if corp.CEO_ID == player.ID {
		return fmt.Errorf("você já é o CEO de %s", corp.Name)
	}

	hasSeat := false
	for _, member := range corp.Board {
		if member.IsPlayer || member.PersonID == player.ID {
			hasSeat = true
			break
		}
	}
	if !hasSeat && corp.GetOwnershipPercentage(player.ID) < 10 {
		return fmt.Errorf("é preciso ser executivo, conselheiro ou deter ao menos 10%% para convocar um proxy fight")
	}

	cost := int64(5_000_000)
	if corp.Cash < cost {
		return fmt.Errorf("a campanha de procuração exige $5M em caixa corporativo")
	}
	oldCEO := corp.CEO_ID
	oldCEOName := oldCEO
	if p := app.World.People[oldCEO]; p != nil {
		oldCEOName = p.FullName()
	}

	proposal := corporation.BoardProposal{
		ID:              fmt.Sprintf("prop_coup_%d", app.Calendar.TotalWeeks),
		Type:            corporation.ProposalReplaceExecutive,
		Title:           "Moção de Destituição do CEO",
		Description:     fmt.Sprintf("Proxy fight para substituir %s por %s na direção executiva.", oldCEOName, player.FullName()),
		Cost:            cost,
		TargetID:        oldCEO,
		TargetName:      oldCEOName,
		ExpectedBenefit: "Renovação da liderança executiva e alinhamento com a visão do conselho.",
	}
	corp.EvaluateBoardProposal(&proposal)
	app.World.PendingBoardVote = &proposal
	corp.Cash -= cost

	if !proposal.Passed {
		return fmt.Errorf("moção rejeitada pelo conselho (%.1f%% a favor); a campanha custou $5M", proposal.TotalWeightFor)
	}

	corp.CEO_ID = player.ID
	player.Role = person.RoleCEO
	player.PositionTitle = "CEO & Presidente do Conselho"
	for i := range corp.Board {
		member := &corp.Board[i]
		if member.IsPlayer || member.PersonID == player.ID {
			member.SeatTitle = "CEO & Presidente do Conselho"
			member.Approval = 100
			member.Loyalty = 100
		} else if member.PersonID == oldCEO {
			member.SeatTitle = "Fundador & Conselheiro"
			member.Approval = maxIntCommand(member.Approval-10, 20)
		}
	}
	if !hasSeat {
		corp.Board = append(corp.Board, corporation.BoardMember{
			PersonID: player.ID, SeatTitle: "CEO & Presidente do Conselho",
			SharesOwned: corp.CapTable[player.ID], Loyalty: 100, Approval: 100,
			IsPlayer: true, Preference: corporation.DirectorPrefGrowth, Personality: "Visionary",
			RepresentingID: player.ID, LastVoteRationale: "Assumiu a liderança após moção vitoriosa.",
		})
	}

	app.World.Archive.AddNews(app.Calendar.String(), "Governança Corporativa",
		fmt.Sprintf("Golpe de Conselho: %s Assume o Comando de %s", player.FullName(), corp.Name),
		fmt.Sprintf("Após um proxy fight, o conselho destituiu %s e elegeu o novo CEO com %.1f%% dos votos.", oldCEOName, proposal.TotalWeightFor),
		"Global Financial Herald")
	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Golpe de Conselho Vitorioso",
		fmt.Sprintf("%s assumiu o cargo de CEO de %s, encerrando a gestão de %s.", player.FullName(), corp.Name, oldCEOName),
		"Governança")
	return nil
}

func maxIntCommand(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// InvestigateRumorCommand directs the intelligence department to verify an unconfirmed rumor.
type InvestigateRumorCommand struct {
	RumorID string
}

func (c InvestigateRumorCommand) Execute(app *App) error {
	for i := range app.World.Rumors {
		if app.World.Rumors[i].ID == c.RumorID {
			app.World.Rumors[i].Status = intelligence.RumorInvestigating
			app.World.Rumors[i].InvestigationProgress = 20
			return nil
		}
	}
	return fmt.Errorf("rumor %s não encontrado", c.RumorID)
}

// PlantDisinformationCommand launches a media spin / rumor campaign.
type PlantDisinformationCommand struct {
	Category string
	Headline string
	Details  string
	TargetID string
}

func (c PlantDisinformationCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil || corp.Cash < 2000000 {
		return fmt.Errorf("capital insuficiente para campanha de desinformação ($2M necessários)")
	}
	corp.Cash -= 2000000

	r := intelligence.Rumor{
		ID:                    fmt.Sprintf("rumor_disinfo_%d", app.Calendar.TotalWeeks),
		Category:              c.Category,
		Headline:              c.Headline,
		Details:               c.Details,
		ConfidencePct:         70,
		TrueFact:              false,
		TargetEntityID:        c.TargetID,
		TargetName:            c.TargetID,
		WeekGenerated:         int(app.Calendar.TotalWeeks),
		ExpiresWeeks:          16,
		Status:                intelligence.RumorUnverified,
		InvestigationProgress: 0,
	}
	app.World.Rumors = append([]intelligence.Rumor{r}, app.World.Rumors...)
	return nil
}

// CourtBoardDirectorCommand allocates favors or stock packages to boost a director's approval.
type CourtBoardDirectorCommand struct {
	DirectorIndex int
	Amount        int64
}

func (c CourtBoardDirectorCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if c.DirectorIndex < 0 || c.DirectorIndex >= len(corp.Board) {
		return fmt.Errorf("índice de diretor inválido")
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("reservas de caixa insuficientes")
	}

	corp.Cash -= c.Amount
	member := &corp.Board[c.DirectorIndex]
	gain := int(c.Amount / 1000000)
	if gain < 5 {
		gain = 5
	} else if gain > 30 {
		gain = 30
	}
	member.Approval += gain
	if member.Approval > 100 {
		member.Approval = 100
	}
	member.Loyalty += gain / 2
	if member.Loyalty > 100 {
		member.Loyalty = 100
	}

	if dirPerson, ok := app.World.People[member.PersonID]; ok {
		dirPerson.AddMemory(person.MemoryFact{
			ID:            fmt.Sprintf("mem_court_%d", app.Calendar.TotalWeeks),
			Type:          person.MemoryGifted,
			Description:   "Recebeu bônus de incentivo e alinhamento do Fundador.",
			Year:          app.Calendar.Year,
			Week:          app.Calendar.Week,
			ImpactTrust:   gain,
			ImpactLoyalty: gain,
		})
	}
	return nil
}

// BuyStockCommand purchases public shares of an exchange-listed company.
type BuyStockCommand struct {
	BuyerType    string // "personal" or "corporate"
	TargetCorpID string
	Shares       int64
}

func (c BuyStockCommand) Execute(app *App) error {
	target := app.World.Corporations[c.TargetCorpID]
	if target == nil {
		return fmt.Errorf("corporação alvo %s não encontrada", c.TargetCorpID)
	}
	if target.IsBankrupt {
		return fmt.Errorf("a empresa %s está em processo de falência", target.Name)
	}
	if !target.IsPubliclyTraded {
		return fmt.Errorf("%s é uma empresa de capital fechado. Faça IPO na aba Corporação (I) ou use U para emitir ações", target.Name)
	}
	if c.Shares <= 0 {
		return fmt.Errorf("quantidade de ações deve ser superior a zero")
	}

	floatShares := target.CapTable["Public Float"]
	institutionalShares := target.CapTable["Institutional"]
	availableShares := floatShares + institutionalShares
	if availableShares <= 0 {
		return fmt.Errorf("não há ações disponíveis para compra (free float e institucionais esgotados)")
	}

	sharesToBuy := c.Shares
	if sharesToBuy > availableShares {
		sharesToBuy = availableShares
	}

	pctOfTotal := float64(sharesToBuy) / float64(target.TotalShares+1)
	effectivePrice := target.SharePrice * (1.0 + pctOfTotal*0.45)
	if effectivePrice < 0.01 {
		effectivePrice = 0.01
	}
	totalCost := int64(float64(sharesToBuy) * effectivePrice)

	player := app.World.GetPlayer()
	playerCorp := app.World.GetPlayerCorp()
	if player == nil {
		return fmt.Errorf("protagonista não encontrado")
	}

	buyerID := player.ID
	if c.BuyerType == "corporate" {
		if playerCorp == nil {
			return fmt.Errorf("nenhuma corporação ativa do jogador")
		}
		if playerCorp.Cash < totalCost {
			return fmt.Errorf("caixa corporativo insuficiente: $%d (requerido $%d)", playerCorp.Cash, totalCost)
		}
		playerCorp.Cash -= totalCost
		buyerID = playerCorp.ID
	} else {
		if player.Wealth < totalCost {
			return fmt.Errorf("fortuna pessoal insuficiente: $%d (requerido $%d)", player.Wealth, totalCost)
		}
		player.Wealth -= totalCost
	}

	fromFloat := sharesToBuy
	if fromFloat > floatShares {
		fromFloat = floatShares
	}
	if fromFloat > 0 {
		if err := target.TransferShares("Public Float", buyerID, fromFloat); err != nil {
			return err
		}
	}
	if remaining := sharesToBuy - fromFloat; remaining > 0 {
		if err := target.TransferShares("Institutional", buyerID, remaining); err != nil {
			return err
		}
	}

	target.SharePrice = effectivePrice
	target.Valuation = int64(target.SharePrice * float64(target.TotalShares))
	if target.Valuation < 1000000 {
		target.Valuation = 1000000
	}

	newPct := target.GetOwnershipPercentage(buyerID)
	tradePct := float64(sharesToBuy) / float64(target.TotalShares) * 100
	if target.ID != app.World.PlayerCorpID && tradePct >= 0.10 {
		usedMaterialInformation := false
		for i := range app.World.Rumors {
			rumor := &app.World.Rumors[i]
			if rumor.TargetEntityID == target.ID && rumor.TrueFact && (rumor.Status == intelligence.RumorConfirmed || rumor.ConfidencePct >= 80) {
				rumor.Status = intelligence.RumorExploited
				usedMaterialInformation = true
			}
		}
		if agency := app.World.GetPlayerIntel(); agency != nil {
			for _, report := range agency.Dossiers {
				if report.TargetEntityID == target.ID && (report.Confidence == intelligence.ConfidenceHigh || report.Confidence == intelligence.ConfidenceVerified) {
					usedMaterialInformation = true
					break
				}
			}
		}
		if usedMaterialInformation {
			increase := 3 + int(math.Ceil(tradePct*6))
			if c.BuyerType == "corporate" {
				increase += 4
			}
			app.World.InsiderTradingRisk += increase
			if app.World.InsiderTradingRisk > 100 {
				app.World.InsiderTradingRisk = 100
			}
		}
	}

	applyShareholderControl(app, target)
	sim.RefreshCorporateInvestmentValues(app.World)
	if playerCorp != nil {
		playerCorp.RecalculateValuation()
	}

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Ordem de Compra de Ações",
		fmt.Sprintf("Adquiridas %d ações de %s (%s) a $%.2f/ação. Posição atual: %.1f%%.",
			sharesToBuy, target.Name, target.Ticker, effectivePrice, newPct), "Mercado")

	if newPct >= 5.0 {
		app.World.Archive.AddNews(app.Calendar.String(), "Mercado de Capitais",
			fmt.Sprintf("Aquisição Significativa em %s", target.Name),
			fmt.Sprintf("Investidores registraram compra de bloco acionário relevante de %d ações (%.1f%% do capital).", sharesToBuy, newPct),
			"Wall Street Daily")
	}

	return nil
}

// applyShareholderControl keeps board seats, CEO control and subsidiary status
// in sync with the player's combined personal + corporate stake.
func applyShareholderControl(app *App, target *corporation.Corporation) {
	if app == nil || app.World == nil || target == nil {
		return
	}
	if target.ID == app.World.PlayerCorpID {
		return
	}
	player := app.World.GetPlayer()
	playerCorp := app.World.GetPlayerCorp()
	if player == nil {
		return
	}
	personalShares := target.CapTable[player.ID]
	corpShares := int64(0)
	if playerCorp != nil {
		corpShares = target.CapTable[playerCorp.ID]
	}
	totalShares := personalShares + corpShares
	totalPct := 0.0
	if target.TotalShares > 0 {
		totalPct = float64(totalShares) / float64(target.TotalShares) * 100
	}
	corpPct := 0.0
	if playerCorp != nil && target.TotalShares > 0 {
		corpPct = float64(corpShares) / float64(target.TotalShares) * 100
	}

	seatIndex := -1
	for i := range target.Board {
		member := &target.Board[i]
		if member.PersonID == player.ID || member.RepresentingID == player.ID ||
			(playerCorp != nil && member.RepresentingID == playerCorp.ID) {
			seatIndex = i
			break
		}
	}

	if totalPct >= 10 {
		title := "Conselheiro Representante do Investidor"
		if totalPct >= 50 {
			title = "Presidente do Conselho & Controlador"
		}
		if seatIndex == -1 {
			target.Board = append(target.Board, corporation.BoardMember{
				PersonID:          player.ID,
				SeatTitle:         title,
				SharesOwned:       totalShares,
				Loyalty:           80,
				Approval:          85,
				IsPlayer:          true,
				Preference:        corporation.DirectorPrefGrowth,
				Personality:       "Visionary",
				Demands:           "Alinhamento estratégico com o controlador.",
				RepresentingID:    player.ID,
				LastVoteRationale: "Assento conquistado por peso acionário relevante.",
			})
		} else {
			member := &target.Board[seatIndex]
			member.PersonID = player.ID
			member.RepresentingID = player.ID
			member.SharesOwned = totalShares
			member.IsPlayer = true
			member.SeatTitle = title
			if member.Approval == 0 {
				member.Approval = 80
			}
		}
	} else if seatIndex != -1 {
		target.Board = append(target.Board[:seatIndex], target.Board[seatIndex+1:]...)
	}

	if totalPct >= 50 {
		previousCEO := target.CEO_ID
		target.CEO_ID = player.ID
		if corpPct >= 50 && playerCorp != nil {
			target.ParentCorpID = playerCorp.ID
		} else {
			target.ParentCorpID = ""
		}
		if previousCEO != player.ID {
			app.World.Archive.AddNews(app.Calendar.String(), "M&A e Controle Societário",
				fmt.Sprintf("Nova Liderança: %s Assume Controle Majoritário de %s", player.FullName(), target.Name),
				fmt.Sprintf("A posição combinada de %.1f%% do capital votante consolidou o controle da mesa diretora.", totalPct),
				"Global Financial Herald")
		}
	} else {
		if playerCorp != nil && target.ParentCorpID == playerCorp.ID {
			target.ParentCorpID = ""
		}
	}
}

// SellStockCommand liquidates shares of an exchange-listed company back into the public float.
type SellStockCommand struct {
	SellerType   string // "personal" or "corporate"
	TargetCorpID string
	Shares       int64
}

func (c SellStockCommand) Execute(app *App) error {
	target := app.World.Corporations[c.TargetCorpID]
	if target == nil {
		return fmt.Errorf("corporação alvo %s não encontrada", c.TargetCorpID)
	}
	if !target.IsPubliclyTraded {
		return fmt.Errorf("%s é uma empresa de capital fechado. Venda deve ser negociada de forma privada", target.Name)
	}
	if c.Shares <= 0 {
		return fmt.Errorf("quantidade de ações deve ser superior a zero")
	}

	player := app.World.GetPlayer()
	playerCorp := app.World.GetPlayerCorp()
	if player == nil {
		return fmt.Errorf("protagonista não encontrado")
	}

	sellerID := player.ID
	if c.SellerType == "corporate" {
		if playerCorp == nil {
			return fmt.Errorf("nenhuma corporação ativa")
		}
		sellerID = playerCorp.ID
	}

	currentShares := target.CapTable[sellerID]
	if currentShares <= 0 {
		return fmt.Errorf("você não possui ações de %s", target.Name)
	}

	sharesToSell := c.Shares
	if sharesToSell > currentShares {
		sharesToSell = currentShares
	}

	pctOfTotal := float64(sharesToSell) / float64(target.TotalShares+1)
	effectivePrice := target.SharePrice * (1.0 - pctOfTotal*0.30)
	if effectivePrice < 0.01 {
		effectivePrice = 0.01
	}
	proceeds := int64(float64(sharesToSell) * effectivePrice)

	if err := target.TransferShares(sellerID, "Public Float", sharesToSell); err != nil {
		return err
	}

	target.SharePrice = effectivePrice
	target.Valuation = int64(target.SharePrice * float64(target.TotalShares))
	if target.Valuation < 1000000 {
		target.Valuation = 1000000
	}

	if c.SellerType == "corporate" {
		playerCorp.Cash += proceeds
	} else {
		player.Wealth += proceeds
	}

	remainingShares := target.CapTable[sellerID]
	remainingPct := target.GetOwnershipPercentage(sellerID)
	applyShareholderControl(app, target)
	sim.RefreshCorporateInvestmentValues(app.World)
	if playerCorp != nil {
		playerCorp.RecalculateValuation()
	}

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Ordem de Venda de Ações",
		fmt.Sprintf("Liquidadas %d ações de %s (%s) gerando $%dM em caixa. Posição restante: %.1f%% (%d ações).",
			sharesToSell, target.Name, target.Ticker, proceeds/1000000, remainingPct, remainingShares), "Mercado")

	return nil
}

// NegotiatePrivateInvestmentCommand proposes a primary equity capital infusion into a private company.
type NegotiatePrivateInvestmentCommand struct {
	InvestorType    string // "personal" or "corporate"
	TargetCorpID    string
	CashOffer       int64
	RequestedShares int64
}

func (c NegotiatePrivateInvestmentCommand) Execute(app *App) error {
	target := app.World.Corporations[c.TargetCorpID]
	if target == nil {
		return fmt.Errorf("corporação alvo %s não encontrada", c.TargetCorpID)
	}
	if target.IsPubliclyTraded {
		return fmt.Errorf("%s já é pública. Compre ações diretamente pela bolsa de valores", target.Name)
	}
	if c.CashOffer <= 0 {
		return fmt.Errorf("valor de aporte financeiro deve ser positivo")
	}

	player := app.World.GetPlayer()
	playerCorp := app.World.GetPlayerCorp()
	if player == nil {
		return fmt.Errorf("protagonista não encontrado")
	}

	investorID := player.ID
	if c.InvestorType == "corporate" {
		if playerCorp == nil {
			return fmt.Errorf("nenhuma corporação ativa")
		}
		if playerCorp.Cash < c.CashOffer {
			return fmt.Errorf("caixa corporativo insuficiente: $%d (requerido $%d)", playerCorp.Cash, c.CashOffer)
		}
		investorID = playerCorp.ID
	} else {
		if player.Wealth < c.CashOffer {
			return fmt.Errorf("fortuna pessoal insuficiente: $%d (requerido $%d)", player.Wealth, c.CashOffer)
		}
	}

	requestedShares := c.RequestedShares
	if requestedShares <= 0 {
		requestedShares = int64(float64(c.CashOffer) / target.SharePrice)
	}
	if requestedShares <= 0 {
		requestedShares = target.TotalShares / 10
	}

	score := 50
	if target.Cash < 5000000 {
		score += 35
	}
	if target.TotalDebt > int64(float64(target.Valuation)*0.35) {
		score += 20
	}
	impliedVal := float64(c.CashOffer) / (float64(requestedShares) / float64(target.TotalShares+requestedShares))
	if impliedVal >= float64(target.Valuation)*1.10 {
		score += 25
	} else if impliedVal < float64(target.Valuation)*0.80 {
		score -= 40
	}

	rel := app.World.RelGraph.GetRelationship(player.ID, target.CEO_ID)
	if rel != nil {
		score += (rel.Trust - 50) / 2
	}

	if score < 50 {
		return fmt.Errorf("a diretoria de %s recusou a oferta de investimento privado, considerando a diluição incompatível com o plano de negócios", target.Name)
	}

	if c.InvestorType == "corporate" {
		playerCorp.Cash -= c.CashOffer
	} else {
		player.Wealth -= c.CashOffer
	}

	if err := target.IssueNewShares(investorID, requestedShares, c.CashOffer); err != nil {
		return err
	}

	newPct := target.GetOwnershipPercentage(investorID)
	if newPct >= 10.0 {
		target.Board = append(target.Board, corporation.BoardMember{
			PersonID:          investorID,
			SeatTitle:         "Conselheiro Representante de Capital Privado",
			SharesOwned:       target.CapTable[investorID],
			Loyalty:           75,
			Approval:          85,
			IsPlayer:          (investorID == player.ID),
			Preference:        corporation.DirectorPrefGrowth,
			Personality:       "Visionary",
			Demands:           "Expansão acelerada de margens e governança.",
			RepresentingID:    investorID,
			LastVoteRationale: "Aporte de capital primário concluído.",
		})
	}

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Aporte em Capital Fechado (Private Equity)",
		fmt.Sprintf("Investidos $%dM em %s em troca de %d novas ações (%.1f%% de participação).",
			c.CashOffer/1000000, target.Name, requestedShares, newPct), "Investimentos")

	app.World.Archive.AddNews(app.Calendar.String(), "Private Equity",
		fmt.Sprintf("Rodada de Investimento Concluída em %s", target.Name),
		fmt.Sprintf("Aporte de $%dM fortalece a estrutura patrimonial e viabiliza novo ciclo de expansão.", c.CashOffer/1000000),
		"Venture Daily")

	return nil
}

// IssueEquityCommand raises primary corporate capital by issuing new shares to the public or institutional markets.
type IssueEquityCommand struct {
	SharesToIssue int64
}

func (c IssueEquityCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if c.SharesToIssue <= 0 {
		return fmt.Errorf("quantidade de ações emitidas deve ser positiva")
	}

	player := app.World.GetPlayer()
	if player == nil {
		return fmt.Errorf("protagonista não encontrado")
	}

	capitalRaised := int64(float64(c.SharesToIssue) * corp.SharePrice * 0.95)

	playerPct := corp.GetOwnershipPercentage(player.ID)
	if playerPct < 50.0 {
		prop := corporation.BoardProposal{
			ID:              fmt.Sprintf("prop_equity_%d", app.Calendar.TotalWeeks),
			Type:            corporation.ProposalIssueEquity,
			Title:           "Emissão Primária de Novas Ações",
			Description:     fmt.Sprintf("Emissão de %d ações para captação de $%dM.", c.SharesToIssue, capitalRaised/1000000),
			Cost:            0,
			ExpectedBenefit: fmt.Sprintf("Injeção de $%dM em caixa para investimentos e expansão.", capitalRaised/1000000),
		}
		corp.EvaluateBoardProposal(&prop)
		app.World.PendingBoardVote = &prop
		if !prop.Passed {
			return fmt.Errorf("o Conselho de Administração rejeitou a emissão de novas ações (votação favorável: %.1f%%)", prop.TotalWeightFor)
		}
	}

	targetPool := "Public Float"
	if !corp.IsPubliclyTraded {
		targetPool = "Institutional"
	}

	if err := corp.IssueNewShares(targetPool, c.SharesToIssue, capitalRaised); err != nil {
		return err
	}

	newPlayerPct := corp.GetOwnershipPercentage(player.ID)

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Aumento de Capital / Emissão de Ações",
		fmt.Sprintf("Emitidas %d novas ações captando $%dM. Participação do fundador diluída de %.1f%% para %.1f%%.",
			c.SharesToIssue, capitalRaised/1000000, playerPct, newPlayerPct), "Corporativo")

	app.World.Archive.AddNews(app.Calendar.String(), "Empresas",
		fmt.Sprintf("%s Capta $%dM em Follow-on de Ações", corp.Name, capitalRaised/1000000),
		"Oferta primária de ações atraiu forte demanda institucional, fortalecendo a liquidez do balanço.", "Financial Times")

	return nil
}

// ExecuteIPOCommand initiates an Initial Public Offering, taking the private company public.
type ExecuteIPOCommand struct {
	FloatPct float64
}

func (c ExecuteIPOCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if corp.IsPubliclyTraded {
		return fmt.Errorf("a corporação %s já possui capital aberto na bolsa de valores", corp.Name)
	}
	if corp.Valuation < 20000000 {
		return fmt.Errorf("valuation mínimo de $20M exigido para abertura de capital (Valuation atual: $%dM)", corp.Valuation/1000000)
	}

	floatPct := c.FloatPct
	if floatPct <= 0.05 || floatPct >= 0.60 {
		floatPct = 0.25
	}

	player := app.World.GetPlayer()
	if player == nil {
		return fmt.Errorf("protagonista não encontrado")
	}

	playerPct := corp.GetOwnershipPercentage(player.ID)
	if playerPct < 50.0 {
		prop := corporation.BoardProposal{
			ID:              fmt.Sprintf("prop_ipo_%d", app.Calendar.TotalWeeks),
			Type:            corporation.ProposalIPO,
			Title:           "Abertura de Capital na Bolsa (IPO)",
			Description:     fmt.Sprintf("Listagem de %.0f%% do capital no mercado de capitais.", floatPct*100),
			Cost:            5000000,
			ExpectedBenefit: "Liquidez maciça e captação primária de recursos.",
		}
		corp.EvaluateBoardProposal(&prop)
		app.World.PendingBoardVote = &prop
		if !prop.Passed {
			return fmt.Errorf("o Conselho de Administração rejeitou a proposta de IPO (aprovação: %.1f%%)", prop.TotalWeightFor)
		}
	}

	newShares := int64(float64(corp.TotalShares) * (floatPct / (1.0 - floatPct)))
	capitalRaised := int64(float64(newShares) * corp.SharePrice * 0.92)

	corp.IsPubliclyTraded = true
	publicFloatShares := int64(float64(newShares) * 0.65)
	institutionalShares := newShares - publicFloatShares

	if err := corp.IssueNewShares("Public Float", publicFloatShares, capitalRaised); err != nil {
		return err
	}
	corp.CapTable["Institutional"] += institutionalShares
	corp.TotalShares += institutionalShares
	corp.RecalculateValuation()

	corp.Board = append(corp.Board, corporation.BoardMember{
		PersonID:          "inst_rep_market",
		SeatTitle:         "Diretor Representante do Mercado & Minoritários",
		SharesOwned:       institutionalShares,
		Loyalty:           65,
		Approval:          80,
		Preference:        corporation.DirectorPrefDividends,
		Personality:       "Conservative",
		Demands:           "Transparência fiscal, lucros trimestrais consistentes e dividendos regulares.",
		RepresentingID:    "Institutional",
		LastVoteRationale: "Assento criado no âmbito do IPO institucional.",
	})

	newPlayerPct := corp.GetOwnershipPercentage(player.ID)

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Abertura de Capital (IPO Histórico)",
		fmt.Sprintf("%s realizou IPO na bolsa, captando $%dM. Participação do fundador reajustada para %.1f%%.",
			corp.Name, capitalRaised/1000000, newPlayerPct), "Mercado")

	app.World.Archive.AddNews(app.Calendar.String(), "Bolsa de Valores",
		fmt.Sprintf("IPO Histórico: %s Estreia na Bolsa com Captação de $%dM", corp.Name, capitalRaised/1000000),
		"Sino de abertura tocou com forte valorização das ações e alta procura por investidores institucionais.", "Wall Street Journal")

	return nil
}

// SetDividendPolicyCommand adjusts the quarterly net profit dividend payout percentage.
type SetDividendPolicyCommand struct {
	PayoutPct float64
}

// PlaceLimitOrderCommand adds a resting order to the deterministic weekly
// exchange. Settlement happens only if the quote crosses the limit.
type PlaceLimitOrderCommand struct {
	OwnerType     string // personal or corporate
	TargetCorpID  string
	Side          string // buy or sell
	Shares        int64
	LimitPrice    float64
	DurationWeeks uint32
}

func (c PlaceLimitOrderCommand) Execute(app *App) error {
	target := app.World.Corporations[c.TargetCorpID]
	if target == nil || target.IsBankrupt || !target.IsPubliclyTraded {
		return fmt.Errorf("ativo %s indisponível para ordem limitada", c.TargetCorpID)
	}
	if c.Shares <= 0 || c.LimitPrice < 0.01 {
		return fmt.Errorf("quantidade e preço limite devem ser positivos")
	}
	if c.Side != "buy" && c.Side != "sell" {
		return fmt.Errorf("lado inválido da ordem: %s", c.Side)
	}
	owner := app.World.PlayerPersonID
	if c.OwnerType == "corporate" {
		owner = app.World.PlayerCorpID
	}
	if c.Side == "sell" && target.CapTable[owner] < c.Shares {
		return fmt.Errorf("posição insuficiente para registrar a ordem de venda")
	}
	if c.Side == "buy" {
		required := int64(float64(c.Shares) * c.LimitPrice)
		available := int64(0)
		if c.OwnerType == "corporate" {
			if corp := app.World.GetPlayerCorp(); corp != nil {
				available = corp.Cash
			}
		} else if player := app.World.GetPlayer(); player != nil {
			available = player.Wealth
		}
		if available < required {
			return fmt.Errorf("saldo insuficiente para cobrir a ordem: disponível $%dM, necessário $%dM", available/1_000_000, required/1_000_000)
		}
	}
	duration := c.DurationWeeks
	if duration == 0 {
		duration = 13
	}
	order := corporation.StockOrder{
		ID:      fmt.Sprintf("order_%d_%d", app.Calendar.TotalWeeks, len(app.World.StockOrders)+1),
		OwnerID: owner, CorpID: target.ID, Side: c.Side, Shares: c.Shares,
		LimitPrice: c.LimitPrice, CreatedWeek: app.Calendar.TotalWeeks,
		ExpiresWeek: app.Calendar.TotalWeeks + duration, Status: "open",
	}
	app.World.StockOrders = append(app.World.StockOrders, order)
	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Ordem Limitada Registrada",
		fmt.Sprintf("%s de %d ações de %s a $%.2f, válida por %d semanas.", strings.ToUpper(c.Side), c.Shares, target.Ticker, c.LimitPrice, duration), "Mercado")
	return nil
}

// OpenShortPositionCommand borrows stock against 150% cash collateral and
// sells it at the current quote. The liability remains explicit until covered.
type OpenShortPositionCommand struct {
	OwnerType    string
	TargetCorpID string
	Shares       int64
}

func (c OpenShortPositionCommand) Execute(app *App) error {
	target := app.World.Corporations[c.TargetCorpID]
	if target == nil || target.IsBankrupt || !target.IsPubliclyTraded {
		return fmt.Errorf("ação indisponível para venda a descoberto")
	}
	if c.Shares <= 0 || c.Shares > target.CapTable["Public Float"]/2-target.ShortInterestShares {
		return fmt.Errorf("não há ações suficientes disponíveis para aluguel")
	}
	ownerID := app.World.PlayerPersonID
	var cash *int64
	if c.OwnerType == "corporate" {
		ownerID = app.World.PlayerCorpID
		if corp := app.World.GetPlayerCorp(); corp != nil {
			cash = &corp.Cash
		}
	} else if player := app.World.GetPlayer(); player != nil {
		cash = &player.Wealth
	}
	if cash == nil {
		return fmt.Errorf("conta do investidor não encontrada")
	}
	notional := int64(float64(c.Shares) * target.SharePrice)
	collateral := notional * 3 / 2
	if *cash < collateral {
		return fmt.Errorf("margem insuficiente: exigida garantia de $%dM", collateral/1_000_000)
	}
	*cash -= collateral
	*cash += notional
	app.World.ShortPositions = append(app.World.ShortPositions, corporation.ShortPosition{
		OwnerID: ownerID, CorpID: target.ID, Shares: c.Shares, EntryPrice: target.SharePrice,
		Collateral: collateral, OpenedWeek: app.Calendar.TotalWeeks, BorrowFeePct: 0.035,
	})
	target.ShortInterestShares += c.Shares
	target.WeeklyVolume += c.Shares
	target.MarketSentiment = math.Max(0, target.MarketSentiment-2)
	return nil
}

// CoverShortPositionCommand buys borrowed shares back and releases collateral.
type CoverShortPositionCommand struct {
	OwnerType    string
	TargetCorpID string
}

func (c CoverShortPositionCommand) Execute(app *App) error {
	ownerID := app.World.PlayerPersonID
	var cash *int64
	if c.OwnerType == "corporate" {
		ownerID = app.World.PlayerCorpID
		if corp := app.World.GetPlayerCorp(); corp != nil {
			cash = &corp.Cash
		}
	} else if player := app.World.GetPlayer(); player != nil {
		cash = &player.Wealth
	}
	target := app.World.Corporations[c.TargetCorpID]
	if cash == nil || target == nil {
		return fmt.Errorf("posição ou conta não encontrada")
	}
	for i, position := range app.World.ShortPositions {
		if position.OwnerID != ownerID || position.CorpID != target.ID {
			continue
		}
		cost := int64(float64(position.Shares) * target.SharePrice)
		if *cash+position.Collateral < cost {
			return fmt.Errorf("recursos insuficientes para recomprar as ações alugadas")
		}
		*cash += position.Collateral - cost
		target.ShortInterestShares -= position.Shares
		if target.ShortInterestShares < 0 {
			target.ShortInterestShares = 0
		}
		target.WeeklyVolume += position.Shares
		app.World.ShortPositions = append(app.World.ShortPositions[:i], app.World.ShortPositions[i+1:]...)
		return nil
	}
	return fmt.Errorf("nenhuma posição vendida em %s", target.Ticker)
}

func (c SetDividendPolicyCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}

	payout := c.PayoutPct
	if payout < 0 {
		payout = 0
	} else if payout > 0.75 {
		payout = 0.75
	}

	corp.DividendPayoutPct = payout

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Política de Dividendos",
		fmt.Sprintf("Taxa de distribuição de dividendos ajustada para %.0f%% do lucro líquido trimestral.", payout*100), "Corporativo")

	app.World.Archive.AddNews(app.Calendar.String(), "Empresas",
		fmt.Sprintf("%s Atualiza Diretriz de Dividendos para %.0f%%", corp.Name, payout*100),
		"A nova política de proventos equilibra a retenção de caixa para novos investimentos com a remuneração direta aos acionistas.", "Gazeta de Finanças")

	return nil
}

// LaunchHostileTakeoverCommand initiates an unsolicited tender offer on a rival's public equity.
type LaunchHostileTakeoverCommand struct {
	TargetCorpID string
	PremiumPct   float64
}

func (c LaunchHostileTakeoverCommand) Execute(app *App) error {
	playerCorp := app.World.GetPlayerCorp()
	targetCorp := app.World.Corporations[c.TargetCorpID]
	if playerCorp == nil || targetCorp == nil {
		return fmt.Errorf("corporação atacante ou alvo não encontrada")
	}
	if !targetCorp.IsPubliclyTraded || targetCorp.IsBankrupt {
		return fmt.Errorf("o alvo precisa ser uma companhia aberta em atividade")
	}
	if targetCorp.ID == playerCorp.ID {
		return fmt.Errorf("não é possível lançar OPA sobre a própria empresa")
	}

	premium := c.PremiumPct
	if premium < 0.15 {
		premium = 0.15
	} else if premium > 0.60 {
		premium = 0.60
	}

	offerPrice := targetCorp.SharePrice * (1.0 + premium)
	sharesSought := int64(float64(targetCorp.TotalShares) * 0.40)
	estimatedCost := int64(float64(sharesSought) * offerPrice)

	if playerCorp.Cash+playerCorp.Valuation < estimatedCost/2 {
		return fmt.Errorf("capacidade financeira insuficiente para garantir a OPA de %s", formatCommandMoney(estimatedCost))
	}

	offerID := fmt.Sprintf("takeover_player_%d", app.Calendar.TotalWeeks)
	offer := corporation.HostileTenderOffer{
		ID:                  offerID,
		AttackerCorpID:      playerCorp.ID,
		AttackerCorpName:    playerCorp.Name,
		TargetCorpID:        targetCorp.ID,
		TargetCorpName:      targetCorp.Name,
		OfferPricePerShare:  offerPrice,
		PremiumPct:          premium,
		TotalSharesSought:   sharesSought,
		SharesTendered:      0,
		TenderPct:           (float64(targetCorp.CapTable[playerCorp.ID]) / float64(targetCorp.TotalShares)) * 100.0,
		MinimumThresholdPct: 50.1,
		WeeksRemaining:      4,
		TotalDurationWeeks:  4,
		Status:              corporation.TakeoverPending,
		NarrativeLog: []string{
			fmt.Sprintf("%s lançou OPA Hostil a $%.2f/ação (+%.0f%% prêmio) para adquirir o controle.", playerCorp.Name, offerPrice, premium*100),
		},
	}

	app.World.HostileTakeovers = append(app.World.HostileTakeovers, offer)

	app.World.Archive.AddNews(app.Calendar.String(), "Bolsa de Valores & Fusões",
		fmt.Sprintf("OFENSIVA HOSTIL: %s Lança OPA Sobre %s", playerCorp.Name, targetCorp.Name),
		fmt.Sprintf("Oferta agressiva com prêmio de %.0f%% busca comprar 40%% das ações em circulação diretamente do mercado.", premium*100),
		"Financial Times Wire")

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Ataque Hostil de Mercado",
		fmt.Sprintf("Lançada OPA Hostil sobre a rival %s a $%.2f por ação.", targetCorp.Name, offerPrice), "Finanças")

	return nil
}

// ActivatePoisonPillCommand implements defensive shareholder rights plan.
type ActivatePoisonPillCommand struct{}

func (c ActivatePoisonPillCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if !corp.IsPubliclyTraded {
		return fmt.Errorf("pílula de veneno só se aplica a empresas de capital aberto")
	}
	if corp.PoisonPillActive {
		return fmt.Errorf("a pílula de veneno já está ativa no estatuto social")
	}

	cost := int64(10000000)
	if corp.Cash < cost {
		return fmt.Errorf("custo de estruturação jurídica exige $10M em caixa")
	}
	corp.Cash -= cost
	corp.PoisonPillActive = true

	app.World.Archive.AddNews(app.Calendar.String(), "Governança Corporativa",
		fmt.Sprintf("%s Adota Pílula de Veneno (Poison Pill) Estatutária", corp.Name),
		"O Conselho de Administração aprovou plano protetivo de direitos acionários para repelir investidores predatórios.",
		"Gazeta de Negócios")

	return nil
}

// ExecuteCovertHeistCommand directs a tactical black operation to steal research from a rival.
type ExecuteCovertHeistCommand struct {
	TargetCorpID string
	TechID       string
}

func (c ExecuteCovertHeistCommand) Execute(app *App) error {
	res, err := sim.ExecuteIndustrialHeist(app.World, c.TargetCorpID, c.TechID, &app.Calendar, app.PRNG, app.Content)
	if err != nil {
		return err
	}
	if res.Success {
		app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
			"Heist Industrial", res.Headline, "Inteligência")
	}
	return nil
}

// ArrangeDynasticMarriageCommand accepts a pending dynastic alliance.
type ArrangeDynasticMarriageCommand struct {
	OfferID string
}

func (c ArrangeDynasticMarriageCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	corp := app.World.GetPlayerCorp()
	if fam == nil {
		return fmt.Errorf("nenhuma dinastia ativa")
	}

	var targetOffer *family.DynasticMarriageOffer
	for i := range app.World.MarriageOffers {
		if app.World.MarriageOffers[i].ID == c.OfferID && app.World.MarriageOffers[i].IsPending {
			targetOffer = &app.World.MarriageOffers[i]
			break
		}
	}

	if targetOffer == nil {
		return fmt.Errorf("proposta matrimonial não encontrada ou expirada")
	}

	heir := app.World.People[targetOffer.HeirPersonID]
	if heir == nil || !heir.IsAlive {
		return fmt.Errorf("herdeiro não disponível")
	}

	// Create candidate person from the actual offer name.
	candidateID := fmt.Sprintf("spouse_%d_%s", app.Calendar.TotalWeeks, heir.ID)
	nameParts := strings.Fields(targetOffer.CandidateName)
	firstName, lastName := targetOffer.CandidateName, targetOffer.CandidateDynastyName
	if len(nameParts) > 1 {
		firstName = nameParts[0]
		lastName = nameParts[len(nameParts)-1]
	}
	gender := "Feminino"
	if heir.Gender == "Feminino" {
		gender = "Masculino"
	}
	candPerson := &person.Person{
		ID:            candidateID,
		FirstName:     firstName,
		LastName:      lastName,
		Gender:        gender,
		BirthYear:     app.Calendar.Year - 24,
		Age:           24,
		CountryID:     fam.OriginCountryID,
		FamilyID:      fam.ID,
		SpouseID:      heir.ID,
		Wealth:        targetOffer.DowryCash / 2,
		Health:        100,
		PublicTrust:   85,
		Role:          person.RoleFounder,
		PositionTitle: targetOffer.CandidatePosition,
		IsAlive:       true,
		Attributes: person.AttributeSet{
			Intelligence: 75, Charisma: 80, Ambition: 70, Discipline: 75,
			Finance: 80, Politics: 75, Network: 85, Leadership: 70,
		},
	}
	app.World.People[candidateID] = candPerson

	heir.SpouseID = candidateID
	fam.AddMember(candidateID)
	fam.DepositTrustFund(targetOffer.DowryCash)
	fam.Prestige += 15
	if fam.Prestige > 100 {
		fam.Prestige = 100
	}

	if corp != nil {
		corp.GovAccess += targetOffer.PoliticalAffinityBonus
		if corp.GovAccess > 100 {
			corp.GovAccess = 100
		}
	}

	targetOffer.IsPending = false

	app.World.Archive.AddNews(app.Calendar.String(), "Alta Sociedade & Dinastia",
		fmt.Sprintf("Enlace de Poder: %s Casa-se com %s", heir.FullName(), targetOffer.CandidateName),
		fmt.Sprintf("A união sela uma aliança de $%.1fM e estreita laços com o establishment político e financeiro.", float64(targetOffer.DowryCash)/1000000),
		"High Society Chronicle")

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Aliança Matrimonial",
		fmt.Sprintf("Pacto dinástico celebrado com %s (%s). Dote de %s integralizado.",
			targetOffer.CandidateName, targetOffer.CandidateDynastyName, formatCommandMoney(targetOffer.DowryCash)), "Dinastia")

	return nil
}

// StartHeirMentorshipCommand enrolls an heir into an intensive executive apprenticeship track.
type StartHeirMentorshipCommand struct {
	HeirPersonID string
	Track        family.HeirMentorshipTrack
}

func (c StartHeirMentorshipCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	player := app.World.GetPlayer()
	if fam == nil || player == nil {
		return fmt.Errorf("dinastia não ativa")
	}

	heir := app.World.People[c.HeirPersonID]
	if heir == nil || !heir.IsAlive {
		return fmt.Errorf("herdeiro não encontrado")
	}

	if _, exists := app.World.HeirTrainings[c.HeirPersonID]; exists {
		return fmt.Errorf("%s já está matriculado em um programa de mentoria", heir.FullName())
	}

	cost := int64(3000000)
	if fam.TrustFundCash < cost && player.Wealth < cost {
		return fmt.Errorf("custo de mentoria de elite de $3M indisponível no fundo familiar")
	}

	if fam.TrustFundCash >= cost {
		fam.TrustFundCash -= cost
	} else {
		player.Wealth -= cost
	}

	app.World.HeirTrainings[c.HeirPersonID] = family.HeirTraining{
		Track:          c.Track,
		ProgressPct:    0,
		WeeksRemaining: 24,
		WeeklyCost:     100000,
		MentorPersonID: player.ID,
		MentorName:     player.FullName(),
	}

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Mentoria de Herdeiro",
		fmt.Sprintf("%s ingressou no programa de formação avançada em %s.", heir.FullName(), c.Track), "Educação")

	return nil
}

// ResolveDynastyScandalCommand resolves an active family black-sheep incident.
type ResolveDynastyScandalCommand struct {
	ScandalID string
	CoverUp   bool
}

func (c ResolveDynastyScandalCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	player := app.World.GetPlayer()
	if fam == nil || player == nil {
		return fmt.Errorf("nenhuma dinastia ativa")
	}

	var scandal *family.DynastyScandal
	var idx int
	for i := range app.World.ActiveScandals {
		if app.World.ActiveScandals[i].ID == c.ScandalID {
			scandal = &app.World.ActiveScandals[i]
			idx = i
			break
		}
	}

	if scandal == nil {
		return fmt.Errorf("escândalo não encontrado")
	}

	heir := app.World.People[scandal.HeirPersonID]

	if c.CoverUp {
		if fam.TrustFundCash < scandal.BribeCoverCost && player.Wealth < scandal.BribeCoverCost {
			return fmt.Errorf("recursos insuficientes para abafar o caso ($%dM necessários)", scandal.BribeCoverCost/1000000)
		}
		if fam.TrustFundCash >= scandal.BribeCoverCost {
			fam.TrustFundCash -= scandal.BribeCoverCost
		} else {
			player.Wealth -= scandal.BribeCoverCost
		}

		app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
			"Crise Familiar Abafada",
			fmt.Sprintf("Acordo sigiloso de %s encerrou o incidente de %s a portas fechadas.",
				formatCommandMoney(scandal.BribeCoverCost), scandal.HeirName), "Dinastia")
	} else {
		// Disinherit / publicly discipline
		fam.Prestige -= scandal.PrestigePenalty
		if fam.Prestige < 0 {
			fam.Prestige = 0
		}
		player.PublicTrust -= scandal.TrustPenalty
		if player.PublicTrust < 0 {
			player.PublicTrust = 0
		}
		if heir != nil {
			heir.AddMemory(person.MemoryFact{
				ID:            fmt.Sprintf("mem_scandal_%d", app.Calendar.TotalWeeks),
				Type:          person.MemoryHumiliated,
				Description:   "Repreendido publicamente e afastado das decisões da dinastia.",
				Year:          app.Calendar.Year,
				Week:          app.Calendar.Week,
				ImpactLoyalty: -30,
			})
		}

		app.World.Archive.AddNews(app.Calendar.String(), "Escândalo na Elite",
			fmt.Sprintf("Crise na Dinastia: %s Sofre Reprimenda Pública", scandal.HeirName),
			fmt.Sprintf("A liderança da Casa %s recusou privilégios e submeteu o herdeiro às regras estatutárias.", fam.Surname),
			"Tribuna da Manhã")
	}

	// Remove resolved scandal
	app.World.ActiveScandals = append(app.World.ActiveScandals[:idx], app.World.ActiveScandals[idx+1:]...)
	return nil
}

// CounterNemesisCommand disrupts the active scheme of the rival CEO.
type CounterNemesisCommand struct {
	CounterActionType string // "PriceWar", "IntelligenceAudit", "MediaSmear", "RetentionBonus"
}

func (c CounterNemesisCommand) Execute(app *App) error {
	nemesis := app.World.Nemesis
	playerCorp := app.World.GetPlayerCorp()
	if nemesis == nil || playerCorp == nil {
		return fmt.Errorf("nenhum rival ativo no radar")
	}
	rivalCorp := app.World.Corporations[nemesis.ArchRivalCorpID]

	// Only the counter that matches the scheme family disrupts it. Everything
	// else still has a defensive effect, but the clock keeps running.
	disrupts := ai.RecommendedCounter(nemesis.CurrentSchemeID) == c.CounterActionType

	charge := func(cost int64) error {
		if playerCorp.Cash < cost {
			return fmt.Errorf("caixa insuficiente: exige $%d", cost/1_000_000)
		}
		playerCorp.Cash -= cost
		return nil
	}

	switch c.CounterActionType {
	case "PriceWar":
		if err := charge(8_000_000); err != nil {
			return err
		}
		if len(playerCorp.Divisions) > 0 {
			playerCorp.Divisions[0].QualityRating += 4
			playerCorp.Divisions[0].BrandPower += 3
			if playerCorp.Divisions[0].QualityRating > 100 {
				playerCorp.Divisions[0].QualityRating = 100
			}
			if playerCorp.Divisions[0].BrandPower > 100 {
				playerCorp.Divisions[0].BrandPower = 100
			}
		}
		if rivalCorp != nil && len(rivalCorp.Divisions) > 0 {
			rivalCorp.Divisions[0].ProfitMargin -= 0.02
			if rivalCorp.Divisions[0].ProfitMargin < 0.02 {
				rivalCorp.Divisions[0].ProfitMargin = 0.02
			}
		}
		nemesis.RecentPlayerCounterAction = "Contra-ofensiva comercial: sua qualidade subiu e a margem do rival foi comprimida."

	case "IntelligenceAudit":
		if err := charge(5_000_000); err != nil {
			return err
		}
		playerCorp.CounterIntelRating += 10
		if playerCorp.CounterIntelRating > 100 {
			playerCorp.CounterIntelRating = 100
		}
		nemesis.RecentPlayerCounterAction = "Varredura de contrainteligência neutralizou espiões rivais."

	case "MediaSmear":
		if err := charge(10_000_000); err != nil {
			return err
		}
		playerCorp.MarketSentiment += 12
		if playerCorp.MarketSentiment > 100 {
			playerCorp.MarketSentiment = 100
		}
		playerCorp.SharePrice *= 1.02
		if playerCorp.IsPubliclyTraded {
			playerCorp.Valuation = int64(playerCorp.SharePrice * float64(playerCorp.TotalShares))
		}
		nemesis.RivalryScore += 6
		if nemesis.RivalryScore > 100 {
			nemesis.RivalryScore = 100
		}
		nemesis.RecentPlayerCounterAction = "Dossiê vazado na imprensa forçou o rival a recuar e sustentou sua cotação."

	case "RetentionBonus":
		if err := charge(12_000_000); err != nil {
			return err
		}
		if cto := app.World.People[playerCorp.CTO_ID]; cto != nil {
			cto.AddMemory(person.MemoryFact{
				ID:            fmt.Sprintf("mem_bonus_%d", app.Calendar.TotalWeeks),
				Type:          person.MemoryGifted,
				Description:   "Recebeu bônus extraordinário de retenção e reafirmou compromisso.",
				Year:          app.Calendar.Year,
				Week:          app.Calendar.Week,
				ImpactLoyalty: 35,
			})
		}
		for _, execID := range []string{playerCorp.CEO_ID, playerCorp.CFO_ID, playerCorp.COO_ID, playerCorp.CTO_ID} {
			if exec := app.World.People[execID]; exec != nil && exec.Contract != nil {
				exec.Contract.Morale += 10
				if exec.Contract.Morale > 100 {
					exec.Contract.Morale = 100
				}
			}
		}
		nemesis.RecentPlayerCounterAction = "Bônus de retenção garantiu a fidelidade da diretoria técnica."

	case "LobbyCounter":
		if err := charge(6_000_000); err != nil {
			return err
		}
		playerCorp.GovAccess += 5
		if playerCorp.GovAccess > 100 {
			playerCorp.GovAccess = 100
		}
		if rivalCorp != nil {
			rivalCorp.GovAccess -= 4
			if rivalCorp.GovAccess < 0 {
				rivalCorp.GovAccess = 0
			}
		}
		nemesis.RecentPlayerCounterAction = "Contra-lobby no Parlamento preservou seu acesso e isolou o rival."

	case "FinancialDefense":
		if err := charge(15_000_000); err != nil {
			return err
		}
		player := app.World.GetPlayer()
		if player != nil {
			shares := int64(float64(playerCorp.TotalShares) * 0.01)
			if shares > 0 {
				_ = playerCorp.TransferShares("Public Float", player.ID, shares)
			}
		}
		playerCorp.SharePrice *= 1.03
		if playerCorp.IsPubliclyTraded {
			playerCorp.Valuation = int64(playerCorp.SharePrice * float64(playerCorp.TotalShares))
		}
		playerCorp.PoisonPillActive = true
		nemesis.RecentPlayerCounterAction = "Defesa financeira: recompra defensiva elevou seu controle e armou a poison pill."

	default:
		return fmt.Errorf("contra-ação desconhecida: %s", c.CounterActionType)
	}

	if disrupts {
		nemesis.SchemeDisrupted = true
		nemesis.RecentPlayerCounterAction += " Esquema adversário interrompido."
	}

	return nil
}

func formatMoney(amount int64) string {
	if amount >= 1000000000000 || amount <= -1000000000000 {
		return fmt.Sprintf("$%.2fT", float64(amount)/1000000000000.0)
	}
	if amount >= 1000000000 || amount <= -1000000000 {
		return fmt.Sprintf("$%.2fB", float64(amount)/1000000000.0)
	}
	if amount >= 1000000 || amount <= -1000000 {
		return fmt.Sprintf("$%.2fM", float64(amount)/1000000.0)
	}
	if amount >= 1000 || amount <= -1000 {
		return fmt.Sprintf("$%.1fK", float64(amount)/1000.0)
	}
	return fmt.Sprintf("$%d", amount)
}
