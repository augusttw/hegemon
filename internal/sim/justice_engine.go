package sim

import (
	"fmt"

	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/justice"
	"hegemon/internal/rng"
)

const (
	investigationWeeks = 8
	prosecutionWeeks   = 6
	trialWeeks         = 4
)

// OpenCriminalCase starts a criminal proceeding from a serious governance
// failure. Existing active cases are not duplicated.
func OpenCriminalCase(w *domain.World, cal *calendar.Date, charge string) {
	if w == nil || cal == nil {
		return
	}
	if w.CriminalCase != nil && w.CriminalCase.IsActive() {
		return
	}
	evidence := 15 + int(w.EmbezzledTotal/1_000_000) + w.RelatedPartyRisk/2
	if evidence < 15 {
		evidence = 15
	}
	if evidence > 85 {
		evidence = 85
	}
	w.CriminalCase = &justice.CriminalCase{
		ID:         fmt.Sprintf("case_%d", cal.TotalWeeks),
		Charge:     charge,
		Stage:      justice.StageInvestigation,
		OpenedWeek: int(cal.TotalWeeks),
		Evidence:   evidence,
	}
	w.Archive.AddNews(cal.String(), "Justiça",
		"Ministério Público Abre Investigação Criminal contra Controlador",
		fmt.Sprintf("A apuração envolve %s e pode atingir o mandato executivo e o patrimônio pessoal.", charge),
		"Gazeta Jurídica")
	w.AddStrategicAlert("crítico", fmt.Sprintf("INVESTIGAÇÃO CRIMINAL: %s. Contrate defesa e avalie delação ou exílio.", charge), cal.Week)
}

// TickJustice advances the criminal case and applies the verdict.
func TickJustice(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	if w == nil || cal == nil || w.CriminalCase == nil {
		return
	}
	c := w.CriminalCase
	if c.JailedWeeksRemain > 0 {
		c.JailedWeeksRemain--
		if c.JailedWeeksRemain == 0 {
			c.Stage = justice.StageClosed
			c.Verdict = "Pena cumprida"
			w.Archive.AddNews(cal.String(), "Justiça", "Controlador Deixa a Prisão",
				"A pena foi cumprida e o executivo recupera a liberdade civil, ainda com antecedentes.", "Gazeta Jurídica")
		}
		return
	}
	if c.ExileWeeksRemain > 0 {
		c.ExileWeeksRemain--
		if c.ExileWeeksRemain == 0 {
			c.Stage = justice.StageClosed
			c.Verdict = "Exílio encerrado"
			w.Archive.AddNews(cal.String(), "Justiça", "Exílio Político Encerrado",
				"O período de afastamento termina; o retorno político continua controverso.", "Gazeta Jurídica")
		}
		return
	}
	if !c.IsActive() {
		return
	}

	c.WeeksInStage++
	defenseFactor := c.DefenseQuality / 12
	switch c.Stage {
	case justice.StageInvestigation:
		c.Evidence = clampInt(c.Evidence+1+w.RelatedPartyRisk/30-defenseFactor, 0, 100)
		if c.WeeksInStage >= investigationWeeks {
			c.Stage = justice.StageProsecution
			c.WeeksInStage = 0
			w.Archive.AddNews(cal.String(), "Justiça", "Denúncia Formal Oferecida",
				fmt.Sprintf("O Ministério Público denunciou o controlador por %s. Há espaço para delação.", c.Charge),
				"Gazeta Jurídica")
		}
	case justice.StageProsecution:
		c.Evidence = clampInt(c.Evidence+1-defenseFactor/2, 0, 100)
		if c.WeeksInStage >= prosecutionWeeks {
			c.Stage = justice.StageTrial
			c.WeeksInStage = 0
		}
	case justice.StageTrial:
		if c.WeeksInStage >= trialWeeks {
			verdict(w, cal, c)
		}
	}
}

func verdict(w *domain.World, cal *calendar.Date, c *justice.CriminalCase) {
	player := w.GetPlayer()
	fam := w.GetPlayerFamily()
	corp := w.GetPlayerCorp()
	score := c.Evidence - c.DefenseQuality/2
	if score < 55 {
		c.Stage = justice.StageAcquitted
		c.Verdict = "Absolvido por falta de provas"
		c.Fine = 0
		w.RelatedPartyRisk = clampInt(w.RelatedPartyRisk-25, 0, 100)
		w.Archive.AddNews(cal.String(), "Justiça", "Controlador Absolvido",
			"A defesa desmontou a tese da acusação e o tribunal encerrou o processo.", "Gazeta Jurídica")
		return
	}

	fine := int64(0)
	if player != nil {
		fine = player.Wealth / 4
	}
	if fam != nil && fam.TrustFundCash/5 < fine/2 {
		fine += fam.TrustFundCash / 5
	}
	if fine > 60_000_000 {
		fine = 60_000_000
	}
	if player != nil {
		remaining := fine
		paid := player.Wealth
		if paid > remaining {
			paid = remaining
		}
		player.Wealth -= paid
		remaining -= paid
		if remaining > 0 && fam != nil {
			fromTrust := fam.TrustFundCash
			if fromTrust > remaining {
				fromTrust = remaining
			}
			fam.TrustFundCash -= fromTrust
			remaining -= fromTrust
			fromSlush := fam.SlushFundCash
			if fromSlush > remaining {
				fromSlush = remaining
			}
			fam.SlushFundCash -= fromSlush
			remaining -= fromSlush
		}
		if player.Wealth < 0 {
			player.Wealth = 0
		}
		player.PublicTrust = clampInt(player.PublicTrust-20, 0, 100)
	}
	if fam != nil {
		fam.Prestige = clampInt(fam.Prestige-15, 0, 100)
	}
	c.Fine = fine
	c.SentenceWeeks = 8 + (score-55)*3
	c.JailedWeeksRemain = c.SentenceWeeks
	c.Stage = justice.StageConvicted
	c.Verdict = "Condenado por desvio, fraude e obstrução"
	if corp != nil {
		VacateCEOSpot(w, cal, corp.ID, "condenação criminal com pena de prisão")
	}
	w.RelatedPartyRisk = clampInt(w.RelatedPartyRisk-40, 0, 100)
	w.Archive.AddNews(cal.String(), "Justiça",
		fmt.Sprintf("Condenação Criminal: %s é Preso", c.Charge),
		fmt.Sprintf("Pena de %d semanas e multa de $%dM. O conselho afastou o executivo do comando.", c.SentenceWeeks, fine/1_000_000),
		"Gazeta Jurídica")
	w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Condenação Criminal",
		fmt.Sprintf("O controlador foi condenado por %s, multado em $%dM e afastado do comando executivo.", c.Charge, fine/1_000_000), "Justiça")
	w.AddStrategicAlert("crítico", "CONDENAÇÃO CRIMINAL: você está preso e não pode ocupar cargo executivo até o fim da pena.", cal.Week)
}

// ExilePlayer closes the active case through political exile.
func ExilePlayer(w *domain.World, cal *calendar.Date, countryID string) error {
	if w == nil || cal == nil || w.CriminalCase == nil || w.CriminalCase.IsTerminal() {
		return fmt.Errorf("não há processo ativo para negociar exílio")
	}
	if countryID == "" || w.Countries[countryID] == nil {
		return fmt.Errorf("país de exílio inválido")
	}
	player := w.GetPlayer()
	fam := w.GetPlayerFamily()
	if player == nil {
		return fmt.Errorf("protagonista indisponível")
	}
	corp := w.GetPlayerCorp()
	if corp != nil {
		VacateCEOSpot(w, cal, corp.ID, "exílio político")
		corp.GovAccess = 0
		corp.PublicTrust = clampInt(corp.PublicTrust-15, 0, 100)
	}
	player.CountryID = countryID
	if fam != nil {
		fam.OriginCountryID = countryID
		fam.Prestige = clampInt(fam.Prestige-10, 0, 100)
	}
	w.CriminalCase.Stage = justice.StageExiled
	w.CriminalCase.ExileCountryID = countryID
	w.CriminalCase.ExileWeeksRemain = 520
	w.CriminalCase.Verdict = "Exílio político negociado"
	w.CriminalCase.JailedWeeksRemain = 0
	w.RelatedPartyRisk = clampInt(w.RelatedPartyRisk-30, 0, 100)
	w.Archive.AddNews(cal.String(), "Justiça", "Controlador Deixa o País em Exílio Político",
		"Um acordo diplomático encerrou o processo em troca de afastamento por dez anos e perda de acesso ao governo local.",
		"Gazeta Jurídica")
	return nil
}
