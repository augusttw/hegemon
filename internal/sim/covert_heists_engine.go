package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/rng"
)

// ProcessCovertTacticalOps resolves specialized deep-cover black operations.
func ProcessCovertTacticalOps(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	playerCorp := w.GetPlayerCorp()
	if playerCorp == nil {
		return
	}

	agency := w.GetPlayerIntel()
	if agency == nil {
		return
	}

	// Keep report history within reasonable limits
	if len(w.CovertHeistReports) > 15 {
		w.CovertHeistReports = w.CovertHeistReports[:15]
	}
}

// ExecuteIndustrialHeist simulates deep infiltration to steal locked research from a rival.
func ExecuteIndustrialHeist(w *domain.World, targetCorpID string, targetTechID string, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) (*intelligence.CovertHeistResult, error) {
	playerCorp := w.GetPlayerCorp()
	agency := w.GetPlayerIntel()
	targetCorp := w.Corporations[targetCorpID]

	if playerCorp == nil || agency == nil || targetCorp == nil {
		return nil, fmt.Errorf("entidade inválida para operação de roubo industrial")
	}

	// Cost and difficulty
	missionCost := int64(15000000)
	if playerCorp.Cash < missionCost {
		return nil, fmt.Errorf("a infiltração exige $15M em fundos secretos (caixa insuficiente)")
	}
	playerCorp.Cash -= missionCost

	// Calculate success probability based on player intel vs target security
	successChance := 55 + (agency.Allocation.TechDiscovery / 2) + (playerCorp.CounterIntelRating / 3) - (targetCorp.SecurityRating / 2)
	if successChance < 15 {
		successChance = 15
	} else if successChance > 85 {
		successChance = 85
	}

	success := prng.IntRange(0, 100) < successChance
	exposed := prng.IntRange(0, 100) < 30

	techName := targetTechID
	for _, t := range content.Technologies {
		if t.ID == targetTechID {
			techName = t.Name
			break
		}
	}

	res := &intelligence.CovertHeistResult{
		ID:            fmt.Sprintf("heist_%d", cal.TotalWeeks),
		DateStr:       cal.String(),
		OperationType: string(intelligence.OpIndustrialEspionage),
		TargetCorpID:  targetCorp.ID,
		TargetName:    targetCorp.Name,
		Success:       success,
		Exposed:       exposed,
	}

	if success {
		// Unlock or grant tech to player
		alreadyHas := false
		for _, uID := range playerCorp.UnlockedTechIDs {
			if uID == targetTechID {
				alreadyHas = true
				break
			}
		}
		if !alreadyHas {
			playerCorp.UnlockedTechIDs = append(playerCorp.UnlockedTechIDs, targetTechID)
			playerCorp.TechRating += 8
			if playerCorp.TechRating > 100 {
				playerCorp.TechRating = 100
			}
		}
		res.StolenTechID = targetTechID
		res.StolenTechName = techName
		res.Headline = fmt.Sprintf("Heist Industrial Triunfante: Patente '%s' Subtraída da %s", techName, targetCorp.Name)
		res.Details = fmt.Sprintf("Seus agentes extraíram com sucesso a arquitetura e esquemáticos de '%s'. Nossos laboratórios já integraram a tecnologia sem custos de P&D.", techName)

		w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Operação Clandestina",
			fmt.Sprintf("Roubo de propriedade intelectual: Patente '%s' subtraída de %s.", techName, targetCorp.Name), "Inteligência")
	} else {
		res.Headline = fmt.Sprintf("Infiltração Fracassada nos Servidores da %s", targetCorp.Name)
		res.Details = "Os sistemas criptográficos do alvo detectaram a invasão e acionaram contra-medidas antes da extração dos arquivos."
	}

	if exposed {
		playerCorp.PublicTrust -= 10
		if playerCorp.PublicTrust < 0 {
			playerCorp.PublicTrust = 0
		}
		w.Archive.AddNews(cal.String(), "Escândalo Corporativo",
			fmt.Sprintf("Infiltração Clandestina: Tentativa de Espionagem Detectada na %s", targetCorp.Name),
			fmt.Sprintf("Indícios forenses apontam conexões financeiras e de rede com agentes ligados ao grupo %s.", playerCorp.Name),
			"Sentinela Forense")
	}

	w.CovertHeistReports = append([]intelligence.CovertHeistResult{*res}, w.CovertHeistReports...)
	return res, nil
}
