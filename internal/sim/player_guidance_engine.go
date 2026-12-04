package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"math"
)

// InitializePlayerGuidance installs conservative defaults. Rules live in the
// world so saves can later expose fully customizable thresholds without a
// separate preferences database.
func InitializePlayerGuidance(w *domain.World) {
	if w.AlertRules == nil {
		w.AlertRules = make([]domain.AlertRule, 0)
	}
	if w.StrategicAlerts == nil {
		w.StrategicAlerts = make([]domain.StrategicAlert, 0)
	}
	if len(w.AlertRules) == 0 {
		w.AlertRules = []domain.AlertRule{
			{ID: "debt", Label: "Alavancagem crítica", Metric: "debt_ratio", Above: 65, Enabled: true, Severity: "crítico"},
			{ID: "control", Label: "Controle ameaçado", Metric: "ownership", Below: 51, Enabled: true, Severity: "crítico"},
			{ID: "supply", Label: "Produção restringida", Metric: "capacity", Below: 72, Enabled: true, Severity: "alto"},
			{ID: "valuation", Label: "Preço desconectado", Metric: "price_gap", Above: 28, Enabled: true, Severity: "médio"},
			{ID: "security", Label: "Superfície de ataque", Metric: "security", Below: 65, Enabled: true, Severity: "alto"},
			{ID: "liquidity", Label: "Reserva de liquidez", Metric: "cash_runway", Below: 10, Enabled: true, Severity: "alto"},
			{ID: "insider", Label: "Risco regulatório", Metric: "insider_risk", Above: 30, Enabled: true, Severity: "crítico"},
		}
	}
}

// TickPlayerGuidance evaluates saved rules after all causal systems have run.
func TickPlayerGuidance(w *domain.World, cal *calendar.Date) {
	InitializePlayerGuidance(w)
	for i := range w.AlertRules {
		rule := &w.AlertRules[i]
		if !rule.Enabled {
			continue
		}
		value, detail, ok := guidanceMetric(w, rule.Metric)
		if !ok {
			continue
		}
		triggered := (rule.Above != 0 && value > rule.Above) || (rule.Below != 0 && value < rule.Below)
		if !triggered || (rule.LastTriggeredWeek != 0 && cal.TotalWeeks-rule.LastTriggeredWeek < 8) {
			continue
		}
		rule.LastTriggeredWeek = cal.TotalWeeks
		w.StrategicAlerts = append([]domain.StrategicAlert{{
			ID:           fmt.Sprintf("alert_%s_%d", rule.ID, cal.TotalWeeks),
			RuleID:       rule.ID,
			Week:         cal.TotalWeeks,
			Severity:     rule.Severity,
			Message:      fmt.Sprintf("%s: %s", rule.Label, detail),
			CurrentValue: value,
		}}, w.StrategicAlerts...)
	}
	if len(w.StrategicAlerts) > 40 {
		w.StrategicAlerts = w.StrategicAlerts[:40]
	}
	if w.InsiderTradingRisk > 0 {
		w.InsiderTradingRisk--
	}
}

func guidanceMetric(w *domain.World, metric string) (float64, string, bool) {
	corp := w.GetPlayerCorp()
	if corp == nil {
		return 0, "", false
	}
	switch metric {
	case "debt_ratio":
		value := float64(corp.TotalDebt) / float64(maxInt64(corp.FundamentalValue, 1)) * 100
		return value, fmt.Sprintf("dívida equivale a %.0f%% do valor fundamental", value), true
	case "ownership":
		shares := corp.CapTable[w.PlayerPersonID] + corp.CapTable[w.PlayerCorpID] + corp.CapTable[w.PlayerFamilyID]
		if family := w.GetPlayerFamily(); family != nil && family.Holding != nil {
			shares += corp.CapTable[family.Holding.ID]
		}
		value := float64(shares) / float64(maxInt64(corp.TotalShares, 1)) * 100
		return value, fmt.Sprintf("bloco da família controla %.1f%% do capital", value), true
	case "capacity":
		if len(corp.Divisions) == 0 {
			return 100, "", true
		}
		value := 100.0
		for i := range corp.Divisions {
			value = math.Min(value, corp.Divisions[i].CapacityUtilization)
		}
		return value, fmt.Sprintf("uma operação caiu para %.0f%% da capacidade", value), true
	case "price_gap":
		if !corp.IsPubliclyTraded || corp.FundamentalValue <= 0 {
			return 0, "", false
		}
		value := math.Abs(float64(corp.Valuation-corp.FundamentalValue) / float64(corp.FundamentalValue) * 100)
		direction := "acima"
		if corp.Valuation < corp.FundamentalValue {
			direction = "abaixo"
		}
		return value, fmt.Sprintf("bolsa está %.0f%% %s do fundamento", value, direction), true
	case "security":
		return float64(corp.SecurityRating), fmt.Sprintf("segurança está em %d/100", corp.SecurityRating), true
	case "cash_runway":
		weeklyBurn := corp.WeeklyRevenue - corp.WeeklyNetIncome
		if weeklyBurn <= 0 {
			return 999, "caixa não está sendo consumido", true
		}
		value := float64(corp.Cash) / float64(weeklyBurn)
		return value, fmt.Sprintf("caixa cobre aproximadamente %.1f semanas de custos", value), true
	case "insider_risk":
		return float64(w.InsiderTradingRisk), fmt.Sprintf("exposição estimada em %d/100", w.InsiderTradingRisk), true
	default:
		return 0, "", false
	}
}
