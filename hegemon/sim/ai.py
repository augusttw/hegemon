"""AI Megacorporation strategic utility decision engine."""
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle
from hegemon.core.rng import PRNG
from hegemon.domain.models import RDProject
from hegemon.domain.world import World


def process_ai_megacorps(w: World, cal: GameDate, prng: PRNG, content: ContentBundle) -> None:
    """Executes autonomous monthly strategic decisions for non-player corporations."""
    for c_id in sorted(w.corporations.keys()):
        corp = w.corporations[c_id]
        if corp.id == w.player_corp_id or corp.is_bankrupt:
            continue

        # 1. R&D Projects
        if len(corp.active_rd_projects) == 0 and corp.cash > 50_000_000 and content.technologies:
            for tech in content.technologies:
                if tech["id"] in corp.unlocked_tech_ids:
                    continue
                tech_sector = tech.get("sector") or tech.get("sector_id", "ai")
                matches_sector = any(div.sector_id == tech_sector for div in corp.divisions)
                if matches_sector:
                    duration = tech.get("duration_weeks", 24)
                    cost = tech.get("cost", 10_000_000)
                    weekly_funding = cost // duration
                    corp.active_rd_projects.append(RDProject(
                        id=f"rd_{corp.id}_{tech['id']}",
                        tech_id=tech["id"],
                        tech_name=tech.get("name", "Inovação"),
                        sector_id=tech_sector,
                        total_weeks=duration,
                        remaining_weeks=duration,
                        weekly_funding=weekly_funding
                    ))
                    break

        # 2. Division Capex Improvements
        if corp.cash > 40_000_000:
            for div in corp.divisions:
                if div.quality_rating < 85.0 and prng.chance(0.20):
                    capex = 10_000_000
                    corp.cash -= capex
                    div.quality_rating = min(100.0, div.quality_rating + 2.5)
                    div.tech_advantage = min(100.0, div.tech_advantage + 1.5)

        # 3. Debt Repayment
        if corp.valuation > 0:
            debt_ratio = float(corp.total_debt) / float(corp.valuation)
            if debt_ratio > 0.60 and corp.cash > 50_000_000 and corp.debt_facilities:
                repay = min(30_000_000, corp.cash // 2)
                facility = corp.debt_facilities[0]
                if facility.principal >= repay:
                    facility.principal -= repay
                    corp.cash -= repay
                corp.recalculate_debt_total()
