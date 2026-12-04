package sim

import (
	"fmt"

	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/situation"
	"hegemon/internal/rng"
)

// TickCorporateGovernance turns self-dealing exposure into pressure. It is
// deterministic: risk decays slowly, whistleblower noise rises, and audits are
// drawn from the seeded PRNG once the player has accumulated real exposure.
func TickCorporateGovernance(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	if w == nil || cal == nil || prng == nil {
		return
	}
	corp := w.GetPlayerCorp()
	player := w.GetPlayer()
	if corp == nil || player == nil {
		return
	}
	if w.RelatedPartyRisk <= 0 {
		return
	}

	// Slow decay: a clean quarter reduces exposure, but never erases history.
	if cal.TotalWeeks%4 == 0 && w.RelatedPartyRisk > 0 {
		w.RelatedPartyRisk--
	}

	if w.RelatedPartyRisk >= 60 && cal.TotalWeeks%26 == 0 {
		w.AddStrategicAlert("alto",
			fmt.Sprintf("Denúncia anônima: R$ %dM em transações com partes relacionadas estão sob escrutínio interno.", w.EmbezzledTotal/1_000_000),
			cal.Week)
		if w.Archive != nil {
			w.Archive.AddNews(cal.String(), "Governança",
				"Denúncia Anônima Expõe Transações com Partes Relacionadas",
				"Um canal de ética recebeu documentos sobre contratos e transferências entre empresas ligadas ao controlador.",
				"Corporate Governance Review")
		}
	}

	if w.PendingSituation != nil || w.PendingEvent != nil {
		return
	}
	for _, active := range w.ActiveSituations {
		if active.Type == situation.SitEmbezzlementAudit {
			return
		}
	}
	for _, record := range w.SituationHistory {
		if record.Type == string(situation.SitEmbezzlementAudit) && int(cal.TotalWeeks)-record.ResolvedWeek < 52 {
			return
		}
	}

	chance := float64(w.RelatedPartyRisk) / 2600.0 // 0.8% at 20, ~3.8% at 100
	if w.RelatedPartyRisk >= 80 {
		chance += 0.025
	}
	if !prng.Chance(chance) {
		return
	}
	createEmbezzlementAudit(w, cal, corp)
}

func createEmbezzlementAudit(w *domain.World, cal *calendar.Date, corp *corporation.Corporation) {
	fam := w.GetPlayerFamily()
	if corp == nil || fam == nil {
		return
	}
	repay := minInt64(w.EmbezzledTotal, fam.SlushFundCash+fam.TrustFundCash)
	evidence := w.EmbezzledTotal
	if evidence > 0 {
		evidence = evidence / 1_000_000
	}
	cfiID := corp.CFO_ID
	cfiName := "o Diretor Financeiro"
	if cfo := w.People[cfiID]; cfo != nil && cfo.IsAlive {
		cfiName = cfo.FullName()
	}
	sit := &situation.Situation{
		ID:            fmt.Sprintf("sit_embezzlement_%d", cal.TotalWeeks),
		Type:          situation.SitEmbezzlementAudit,
		Title:         "Auditoria Forense no Caixa Corporativo",
		Category:      "Governança",
		Stage:         1,
		MaxStages:     1,
		CreatedWeek:   int(cal.TotalWeeks),
		DeadlineWeeks: 4,
		Actors: []situation.SituationActor{
			{PersonID: cfiID, PersonName: cfiName, RoleTitle: "Diretor Financeiro", Stance: "Nervoso"},
			{CorpID: corp.ID, CorpName: corp.Name, RoleTitle: "Empresa auditada", Stance: "Sob escrutínio"},
			{PersonName: "Comitê de Auditoria Independente", RoleTitle: "Auditor externo", Stance: "Cético"},
		},
		Context: fmt.Sprintf("O comitê de auditoria cruzou transferências, contratos com partes relacionadas e registros de despesa. Há aproximadamente $%dM em exposição. A reunião decisiva é na próxima semana e o conselho quer uma resposta antes do relatório final.", evidence),
		KnownInfo: []string{
			fmt.Sprintf("Risco de governança atual: %d/100.", w.RelatedPartyRisk),
			fmt.Sprintf("Total desviado/comprometido historicamente: $%dM.", evidence),
			"O auditor tem acesso a extratos, e-mails e contratos assinados.",
			"Uma devolução voluntária reduz drasticamente a sanção.",
		},
		UncertainInfo: []string{
			"O CFO pode estar disposto a assumir a culpa em troca de uma saída dourada (Confiança: 55%).",
			"O auditor pode aceitar um acordo se o valor for alto o suficiente (Confiança: 35%).",
		},
		Options: []situation.SituationOption{
			{
				ID:              "opt_audit_repay",
				Label:           fmt.Sprintf("Devolver $%dM ao caixa e cooperar integralmente", repay/1_000_000),
				Description:     "Usa o caixa dois e o fundo familiar para reparar a empresa e entregar os registros ao comitê.",
				MinFamilyCash:   repay,
				RiskPct:         8,
				RiskConsequence: "a devolução foi registrada como confissão e o regulador abriu processo autônomo.",
				Effects: situation.SituationOptionEffects{
					FamilyCashDelta:       -repay,
					RelatedPartyRiskDelta: -45,
					PublicTrustDelta:      2,
					BoardApprovalDelta:    4,
				},
				NarrativeOutcome: "A devolução voluntária encerrou a auditoria com multa simbólica e preservou o mandato executivo.",
			},
			{
				ID:              "opt_audit_scapegoat",
				Label:           fmt.Sprintf("Culpar %s e pagar uma saída dourada ($3M)", cfiName),
				Description:     "Transforma o CFO no responsável, demite-o e tenta salvar o restante da diretoria.",
				MinCash:         3_000_000,
				RiskPct:         35,
				RiskConsequence: "o CFO entregou e-mails que apontavam para o controlador, ampliando a investigação.",
				Effects: situation.SituationOptionEffects{
					Cost:                  3_000_000,
					FirePersonID:          cfiID,
					RelatedPartyRiskDelta: -12,
					BoardApprovalDelta:    -8,
					PublicTrustDelta:      -2,
				},
				NarrativeOutcome: "O CFO saiu como bode expiatório e o conselho aceitou a versão, por enquanto.",
			},
			{
				ID:              "opt_audit_bribe",
				Label:           "Subornar o auditor com caixa dois ($5M)",
				Description:     "Tenta comprar o silêncio do comitê antes do relatório final.",
				MinSlushFund:    5_000_000,
				RiskPct:         55,
				RiskConsequence: "o auditor gravou a oferta e entregou tudo ao regulador.",
				RiskEffects: situation.SituationRiskEffects{
					RelatedPartyRisk:  25,
					ForceResign:       true,
					PublicTrustDelta:  -12,
					StartCriminalCase: true,
				},
				Effects: situation.SituationOptionEffects{
					SlushFundDelta:        -5_000_000,
					RelatedPartyRiskDelta: 5,
				},
				NarrativeOutcome: "O auditor aceitou o acordo e o relatório final saiu sem menção às transferências.",
			},
			{
				ID:              "opt_audit_resign",
				Label:           "Renunciar ao cargo e preservar a fortuna",
				Description:     "Entrega o mandato ao conselho, mantém as ações e evita a exposição criminal.",
				RiskPct:         10,
				RiskConsequence: "a renúncia foi negociada tarde demais e o regulador pediu o bloqueio de bens.",
				Effects: situation.SituationOptionEffects{
					ForcePlayerResign:     true,
					RelatedPartyRiskDelta: -30,
					BoardApprovalDelta:    -5,
					PublicTrustDelta:      -3,
				},
				NarrativeOutcome: "Você deixou o comando em silêncio. O conselho aceitou a renúncia e a fortuna familiar permaneceu intacta.",
			},
		},
	}
	w.ActiveSituations[sit.ID] = sit
	w.PendingSituation = sit
	if repay <= 0 {
		// If there is nothing left to return, the "cooperate" option is not
		// a free way to erase exposure.
		sit.Options = sit.Options[1:]
	}
}

// resolveEmbezzlementExpiry is the price of ignoring audit pressure.
func resolveEmbezzlementExpiry(w *domain.World, cal *calendar.Date, sit *situation.Situation) {
	corp := w.GetPlayerCorp()
	player := w.GetPlayer()
	if corp == nil {
		return
	}
	fine := corp.Cash / 10
	if fine > 25_000_000 {
		fine = 25_000_000
	}
	if fine < 1_000_000 {
		fine = 1_000_000
	}
	corp.Cash -= fine
	corp.PublicTrust -= 10
	if corp.PublicTrust < 0 {
		corp.PublicTrust = 0
	}
	if player != nil {
		player.PublicTrust -= 8
		if player.PublicTrust < 0 {
			player.PublicTrust = 0
		}
	}
	VacateCEOSpot(w, cal, corp.ID, "auditoria forense e perda de confiança do conselho")
	OpenCriminalCase(w, cal, "Desvio de caixa, fraude contábil e obstrução")
	w.RelatedPartyRisk -= 10
	if w.RelatedPartyRisk < 0 {
		w.RelatedPartyRisk = 0
	}
	sit.ResolutionSummary = fmt.Sprintf("O prazo venceu sem acordo. O conselho afastou o CEO, impôs multa de $%dM e entregou os registros ao regulador.", fine/1_000_000)
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
