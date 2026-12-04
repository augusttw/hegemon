package sim

import (
	"fmt"
	"sort"

	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/narrative"
	"hegemon/internal/domain/situation"
	"hegemon/internal/rng"
)

// ScheduleTrigger queues a consequence to surface after delayWeeks.
// It is deterministic and serialized with the world.
func ScheduleTrigger(w *domain.World, currentWeek int, situationType, sourceSituationID, optionID string, delayWeeks int, headline, payload, targetCorpID string) {
	if w == nil || situationType == "" {
		return
	}
	if delayWeeks < 1 {
		delayWeeks = 4
	}
	week := currentWeek
	trigger := narrative.ScheduledTrigger{
		ID:                fmt.Sprintf("trg_%s_%d_%s", situationType, week, sourceSituationID),
		SituationType:     situationType,
		SourceSituationID: sourceSituationID,
		SourceOptionID:    optionID,
		CreatedWeek:       week,
		DueWeek:           week + delayWeeks,
		TargetCorpID:      targetCorpID,
		Headline:          headline,
		Payload:           payload,
	}
	w.ScheduledTriggers = append(w.ScheduledTriggers, trigger)
	if len(w.ScheduledTriggers) > 40 {
		w.ScheduledTriggers = w.ScheduledTriggers[len(w.ScheduledTriggers)-40:]
	}
}

// RecordSituation appends a bounded durable record of a resolved dilemma.
func RecordSituation(w *domain.World, currentWeek int, sit *situation.Situation, optionID string, expired bool) {
	if w == nil || sit == nil {
		return
	}
	week := currentWeek
	w.SituationHistory = append(w.SituationHistory, narrative.SituationRecord{
		ID:           sit.ID,
		Type:         string(sit.Type),
		Title:        sit.Title,
		Category:     sit.Category,
		ResolvedWeek: week,
		OptionID:     optionID,
		Summary:      sit.ResolutionSummary,
		Expired:      expired,
	})
	if len(w.SituationHistory) > 60 {
		w.SituationHistory = w.SituationHistory[len(w.SituationHistory)-60:]
	}
}

// ProcessScheduledTriggers materializes due consequences. If another dilemma is
// already pending, the trigger waits instead of being lost.
func ProcessScheduledTriggers(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	if w == nil || len(w.ScheduledTriggers) == 0 {
		return
	}
	kept := make([]narrative.ScheduledTrigger, 0, len(w.ScheduledTriggers))
	for _, trigger := range w.ScheduledTriggers {
		if trigger.Consumed {
			continue
		}
		if trigger.DueWeek > int(cal.TotalWeeks) {
			kept = append(kept, trigger)
			continue
		}
		if w.PendingSituation != nil || w.PendingEvent != nil {
			kept = append(kept, trigger)
			continue
		}
		if !materializeTrigger(w, cal, prng, trigger) {
			// No handler: keep it pending for a later pass rather than dropping it.
			kept = append(kept, trigger)
		}
	}
	w.ScheduledTriggers = kept
}

func materializeTrigger(w *domain.World, cal *calendar.Date, prng *rng.PRNG, trigger narrative.ScheduledTrigger) bool {
	switch trigger.SituationType {
	case "rival_acquired_startup":
		createRivalStartupConsequence(w, cal, trigger)
		return true
	case "regulator_escalation":
		createEscalationSituation(w, cal, situation.SitGovInvestigation, "O regulador abriu um processo formal após a sinalização de risco.", trigger)
		return true
	case "nemesis_retaliation":
		createEscalationSituation(w, cal, situation.SitHostileTakeover, "O rival arquitetou uma retaliação direta após sua ofensiva.", trigger)
		return true
	}
	return false
}

func createRivalStartupConsequence(w *domain.World, cal *calendar.Date, trigger narrative.ScheduledTrigger) {
	playerCorp := w.GetPlayerCorp()
	if playerCorp == nil {
		return
	}
	rivalName := "um concorrente"
	rivalID := ""
	ids := sortedCorpIDs(w)
	for _, id := range ids {
		if id == playerCorp.ID {
			continue
		}
		if c := w.Corporations[id]; c != nil && !c.IsBankrupt {
			rivalName = c.Name
			rivalID = c.ID
			break
		}
	}
	startupName := trigger.Payload
	if startupName == "" {
		startupName = "a startup recusada"
	}
	sitID := fmt.Sprintf("sit_startup_consequence_%d", cal.TotalWeeks)
	sit := &situation.Situation{
		ID:            sitID,
		Type:          situation.SitRivalDistress,
		Title:         fmt.Sprintf("Consequência: %s absorveu %s", rivalName, startupName),
		Category:      "Mercado",
		Stage:         1,
		MaxStages:     1,
		CreatedWeek:   int(cal.TotalWeeks),
		DeadlineWeeks: 4,
		Actors: []situation.SituationActor{
			{CorpID: rivalID, CorpName: rivalName, RoleTitle: "Adquirente da startup", Stance: "Agressivo"},
			{CorpID: playerCorp.ID, CorpName: playerCorp.Name, RoleTitle: "Preterido na negociação", Stance: "Reativo"},
		},
		Context: fmt.Sprintf("A fundadora de %s fechou com %s depois da sua recusa. O laboratório agora alimenta o pipeline do rival e a patente começa a aparecer nos produtos deles.", startupName, rivalName),
		KnownInfo: []string{
			"A tecnologia já está integrada ao portfólio do concorrente.",
			"Uma licença de retorno ainda é possível, mas o preço subiu.",
		},
		UncertainInfo: []string{
			"A fundadora pode aceitar voltar se receber autonomia de pesquisa (Confiança: 55%).",
		},
		Options: []situation.SituationOption{
			{
				ID:               "opt_license_back",
				Label:            "Licenciar a tecnologia de volta por $30M",
				Description:      "Paga royalties antecipados para recuperar acesso ao pipeline perdido.",
				MinCash:          30_000_000,
				RiskPct:          15,
				RiskConsequence:  "o rival embutiu cláusulas de exclusividade que atrasaram a integração.",
				Effects:          situation.SituationOptionEffects{Cost: 30_000_000, TechBonus: 8, MarginDelta: 0.02, BoardApprovalDelta: 3},
				NarrativeOutcome: "O acordo de licenciamento reabriu o pipeline e a patente voltou ao seu laboratório.",
			},
			{
				ID:               "opt_internal_race",
				Label:            "Lançar programa interno de pesquisa acelerada ($12M)",
				Description:      "Compete pelo mesmo avanço com equipe própria, sem depender do rival.",
				MinCash:          12_000_000,
				RiskPct:          35,
				RiskConsequence:  "a equipe interna não conseguiu reproduzir o resultado e queimou o orçamento.",
				Effects:          situation.SituationOptionEffects{Cost: 12_000_000, TechBonus: 4, BoardApprovalDelta: -3},
				NarrativeOutcome: "O programa interno manteve o laboratório vivo e reduziu a dependência do rival.",
			},
			{
				ID:               "opt_focus_core",
				Label:            "Aceitar a perda e concentrar recursos no núcleo",
				Description:      "Reconhece o erro de avaliação e protege o caixa.",
				RiskPct:          0,
				Effects:          situation.SituationOptionEffects{PrestigeDelta: -3, BoardApprovalDelta: 2},
				NarrativeOutcome: "A disciplina de capital preservou o caixa, mas o rival ganhou uma dianteira tecnológica.",
			},
		},
	}
	w.ActiveSituations[sitID] = sit
	w.PendingSituation = sit
	if w.Archive != nil {
		w.Archive.AddNews(cal.String(), "Mercado", sit.Title, "A startup recusada foi absorvida por um concorrente.", "Gazeta Estratégica")
	}
}

func createEscalationSituation(w *domain.World, cal *calendar.Date, sitType situation.SituationType, context string, trigger narrative.ScheduledTrigger) {
	playerCorp := w.GetPlayerCorp()
	if playerCorp == nil {
		return
	}
	sitID := fmt.Sprintf("sit_scheduled_%s_%d", sitType, cal.TotalWeeks)
	sit := &situation.Situation{
		ID:            sitID,
		Type:          sitType,
		Title:         "Escalada: " + trigger.Headline,
		Category:      "Corporativo",
		Stage:         1,
		MaxStages:     1,
		CreatedWeek:   int(cal.TotalWeeks),
		DeadlineWeeks: 4,
		Actors: []situation.SituationActor{
			{CorpID: playerCorp.ID, CorpName: playerCorp.Name, RoleTitle: "Sua corporação", Stance: "Sob pressão"},
		},
		Context:       context,
		KnownInfo:     []string{"A situação foi gerada pelas suas decisões anteriores.", "Ignorar o problema agora tem custo político."},
		UncertainInfo: []string{"Um acordo preventivo pode conter a escalada (Confiança: 60%)."},
		Options: []situation.SituationOption{
			{
				ID:               "opt_contain",
				Label:            "Contenção preventiva ($8M)",
				Description:      "Mobiliza advogados, lobistas e comunicação para reduzir o dano.",
				MinCash:          8_000_000,
				RiskPct:          10,
				RiskConsequence:  "a contenção chegou tarde e o dano público já estava feito.",
				Effects:          situation.SituationOptionEffects{Cost: 8_000_000, BoardApprovalDelta: 4, PublicTrustDelta: 3},
				NarrativeOutcome: "A contenção preventiva limitou a escalada e preservou a coalizão do conselho.",
			},
			{
				ID:               "opt_fight",
				Label:            "Enfrentar publicamente o confronto",
				Description:      "Usa sua rede política e de mídia para virar o jogo contra o adversário.",
				RiskPct:          45,
				RiskConsequence:  "a ofensiva virou contra você e o conselho exigiu explicações.",
				Effects:          situation.SituationOptionEffects{GovAccessDelta: -3, PrestigeDelta: 4, BoardApprovalDelta: -4},
				NarrativeOutcome: "A ofensiva pública reposicionou o confronto, mas deixou feridas no conselho.",
			},
		},
	}
	w.ActiveSituations[sitID] = sit
	w.PendingSituation = sit
}

// escalateSituation advances a multi-stage dilemma instead of silently
// expiring it. Every stage resets the deadline and presents harder choices.
func escalateSituation(w *domain.World, cal *calendar.Date, sit *situation.Situation) bool {
	if sit.ArcID != "" {
		// Arc chapters follow their own authored next chapter; generic
		// escalation would break the storyline.
		return false
	}
	if sit.Stage >= sit.MaxStages {
		return false
	}
	sit.Stage++
	sit.WeeksElapsed = 0
	if sit.DeadlineWeeks < 3 {
		sit.DeadlineWeeks = 3
	}
	playerCorp := w.GetPlayerCorp()
	cost := int64(10_000_000)
	if playerCorp != nil {
		cost = playerCorp.Valuation / 200
		if cost < 5_000_000 {
			cost = 5_000_000
		}
		if cost > 40_000_000 {
			cost = 40_000_000
		}
	}
	contexts := map[situation.SituationType]string{
		situation.SitExecutiveDispute: "O prazo venceu sem acordo. O CFO transformou a disputa interna em uma moção formal no conselho, com apoio de fundos institucionais.",
		situation.SitGovInvestigation: "A investigação avançou para fase probatória. Auditores ocuparam o financeiro e o regulador sinaliza uma sanção estrutural.",
		situation.SitFamilyCrisis:     "A crise familiar vazou para a imprensa. Os ramos da dinastia agora disputam publicamente o controle do veículo familiar.",
		situation.SitHostileTakeover:  "O atacante elevou a pressão e convocou uma assembleia extraordinária. O prazo para uma defesa coordenada está acabando.",
		situation.SitBankingCrisis:    "A crise de liquidez contaminou a linha de crédito rotativo. Os bancos exigem garantias adicionais imediatas.",
	}
	context, ok := contexts[sit.Type]
	if !ok {
		context = "O prazo venceu sem decisão e a situação se deteriorou. Agora resta administrar o dano com menos margem de manobra."
	}
	sit.Context = context
	sit.KnownInfo = append(sit.KnownInfo, "A escalada ocorreu porque a rodada anterior terminou sem decisão.")
	sit.UncertainInfo = append(sit.UncertainInfo, "Um acordo de última hora ainda pode evitar o pior (Confiança: 50%).")
	sit.Options = []situation.SituationOption{
		{
			ID:               fmt.Sprintf("%s_stage%d_contain", sit.ID, sit.Stage),
			Label:            fmt.Sprintf("Ceder parcialmente e estabilizar a situação (%s)", fmtMoney(cost)),
			Description:      "Compra tempo e reduz o dano imediato, mas entrega parte do controle.",
			MinCash:          cost,
			RiskPct:          10,
			RiskConsequence:  "a concessão foi lida como fraqueza e animou os adversários.",
			Effects:          situation.SituationOptionEffects{Cost: cost, BoardApprovalDelta: 3, PublicTrustDelta: -3},
			NarrativeOutcome: "A concessão estabilizou a crise, ainda que com perda de iniciativa.",
		},
		{
			ID:               fmt.Sprintf("%s_stage%d_fight", sit.ID, sit.Stage),
			Label:            "Escalar o confronto e tentar virar o jogo",
			Description:      "Aposta na força política e na coerção para encerrar a disputa de uma vez.",
			RiskPct:          50,
			RiskConsequence:  "a escalada saiu do controle e o conselho abriu um processo interno.",
			Effects:          situation.SituationOptionEffects{GovAccessDelta: -6, BoardApprovalDelta: -8, PrestigeDelta: 5, CounterIntelGain: 8},
			NarrativeOutcome: "O confronto foi levado ao limite; o resultado definiu quem manda na organização.",
		},
		{
			ID:               fmt.Sprintf("%s_stage%d_mediate", sit.ID, sit.Stage),
			Label:            "Buscar mediação institucional ($5M)",
			Description:      "Traz um mediador externo para preservar o valor e a governança.",
			MinCash:          5_000_000,
			RiskPct:          20,
			RiskConsequence:  "o mediador favoreceu a outra parte e impôs termos desfavoráveis.",
			Effects:          situation.SituationOptionEffects{Cost: 5_000_000, GovAccessDelta: 4, BoardApprovalDelta: 5},
			NarrativeOutcome: "A mediação preservou a governança e encerrou a escalada com danos controlados.",
		},
	}
	w.Archive.AddNews(cal.String(), "Situações", fmt.Sprintf("Escalada de Crise: %s", sit.Title), context, "Gazeta Estratégica")
	return true
}

// expiryPenalty applies an autonomous consequence when a dilemma dies at its
// final stage, so ignoring a crisis is never free.
func expiryPenalty(w *domain.World, sit *situation.Situation) {
	playerCorp := w.GetPlayerCorp()
	player := w.GetPlayer()
	if playerCorp != nil {
		hit := playerCorp.Cash / 50
		if hit > 20_000_000 {
			hit = 20_000_000
		}
		if hit > 0 {
			playerCorp.Cash -= hit
		}
		playerCorp.PublicTrust -= 8
		if playerCorp.PublicTrust < 0 {
			playerCorp.PublicTrust = 0
		}
		for i := range playerCorp.Board {
			playerCorp.Board[i].Approval -= 5
			if playerCorp.Board[i].Approval < 0 {
				playerCorp.Board[i].Approval = 0
			}
		}
	}
	if player != nil {
		player.PublicTrust -= 5
		if player.PublicTrust < 0 {
			player.PublicTrust = 0
		}
	}
	sit.ResolutionSummary = "O prazo final venceu sem decisão. A crise foi resolvida por terceiros em condições desfavoráveis, com perda de caixa, confiança e apoio do conselho."
}

// firstRivalCorp returns the nemesis corporation, or the first solvent rival.
func firstRivalCorp(w *domain.World) *corporation.Corporation {
	playerCorp := w.GetPlayerCorp()
	if playerCorp == nil {
		return nil
	}
	if w.Nemesis != nil {
		if c := w.Corporations[w.Nemesis.ArchRivalCorpID]; c != nil && !c.IsBankrupt {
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
		if c != nil && !c.IsBankrupt && id != playerCorp.ID {
			return c
		}
	}
	return nil
}
