"""Public procurement tenders auction and multi-year government contract awarding."""
import math
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle
from hegemon.core.rng import PRNG
from hegemon.domain.models import GovTender, TenderBid, GovContract, Corporation
from hegemon.domain.world import World


def process_government_procurement(w: World, cal: GameDate, prng: PRNG, content: ContentBundle) -> None:
    """Generates quarterly tenders and adjudicates expired competitions."""
    if cal.total_weeks > 0 and cal.total_weeks % 13 == 0 and content.countries and content.sectors:
        cycle = cal.total_weeks // 13
        country = content.countries[cycle % len(content.countries)]
        sector = content.sectors[(cycle * 5) % len(content.sectors)]
        append_government_tender(w, cal, prng, content, country["id"], sector["id"])

    for tender in list(w.gov_tenders):
        if tender.status != "Aberta" or cal.total_weeks < tender.deadline_weeks:
            continue
        resolve_government_tender(w, cal, tender)


def append_government_tender(w: World, cal: GameDate, prng: PRNG, content: ContentBundle, country_id: str, sector_id: str) -> None:
    for t in w.gov_tenders:
        if t.status == "Aberta" and t.country_id == country_id and t.sector_id == sector_id:
            return

    c_name = next((c["name"] for c in content.countries if c["id"] == country_id), country_id)
    s_name = next((s["name"] for s in content.sectors if s["id"] == sector_id), sector_id.upper())

    budget = 75_000_000
    m_key = f"{country_id}:{sector_id}"
    if m_key in w.markets:
        budget = int(w.markets[m_key].annual_market_size * 0.04)
    budget = max(20_000_000, min(500_000_000, budget))

    t_id = f"tender_{country_id}_{sector_id}_{cal.total_weeks}"
    tender = GovTender(
        id=t_id,
        title=f"Programa Nacional de {s_name} — {c_name}",
        sector_id=sector_id,
        country_id=country_id,
        annual_budget=budget,
        annual_value=budget,
        duration_years=prng.randint(2, 5),
        required_tech_rating=prng.randint(55, 82),
        deadline_weeks=cal.total_weeks + 8,
        status="Aberta"
    )
    w.gov_tenders.insert(0, tender)


def resolve_government_tender(w: World, cal: GameDate, tender: GovTender) -> None:
    best_bid: TenderBid | None = None

    def consider(candidate: TenderBid) -> None:
        nonlocal best_bid
        corp = w.corporations.get(candidate.corp_id)
        if not corp or corp.is_bankrupt:
            return
        candidate.final_score = score_government_bid(corp, tender, candidate)
        if best_bid is None or candidate.final_score > best_bid.final_score or (candidate.final_score == best_bid.final_score and candidate.corp_id < best_bid.corp_id):
            best_bid = candidate

    if tender.player_bid is not None:
        consider(tender.player_bid)

    for corp_id in sorted(w.corporations.keys()):
        if corp_id == w.player_corp_id:
            continue
        corp = w.corporations[corp_id]
        if not corp or corp.is_bankrupt or not corp.find_division_by_sector(tender.sector_id):
            continue

        strategy = "Equilibrado"
        price_factor = 0.94
        tech_boost = 7
        spend_factor = 0.008
        if corp.personality == "Aggressive":
            strategy, price_factor, tech_boost, spend_factor = "Menor Preço", 0.79, 1, 0.004
        elif corp.personality in ("Technocrat", "Visionary"):
            strategy, price_factor, tech_boost, spend_factor = "Excelência Técnica", 1.06, 15, 0.015

        prep = int(tender.annual_budget * spend_factor)
        prep = min(prep, corp.cash // 20)
        if prep > 0:
            corp.cash -= prep

        bid = TenderBid(
            corp_id=corp.id,
            corp_name=corp.name,
            strategy=strategy,
            annual_price=int(tender.annual_budget * price_factor),
            preparation_spend=prep,
            technical_offer=min(100, corp.tech_rating + tech_boost)
        )
        consider(bid)

    if best_bid is None:
        tender.status = "Encerrada"
        return

    tender.status = "Adjudicada"
    tender.winner_corp_id = best_bid.corp_id
    tender.winning_score = best_bid.final_score
    if tender.player_bid is not None:
        tender.player_bid.won = (best_bid.corp_id == w.player_corp_id)

    w.gov_contracts.append(GovContract(
        id=f"{tender.id}_contract",
        title=tender.title,
        sector_id=tender.sector_id,
        country_id=tender.country_id,
        annual_value=best_bid.annual_price,
        required_tech_rating=tender.required_tech_rating,
        winner_corp_id=best_bid.corp_id,
        remaining_years=tender.duration_years
    ))

    winner_name = w.corporations[best_bid.corp_id].name if best_bid.corp_id in w.corporations else best_bid.corp_id
    w.add_news(
        date_str=cal.formatted(),
        category="Política",
        headline=f"{winner_name} Vence Licitação em {tender.country_id}",
        body=f"Contrato de {tender.title} por {tender.duration_years} anos foi adjudicado com nota {best_bid.final_score:.1f}.",
        publisher="Diário Oficial Internacional",
        week=cal.week,
        year=cal.year
    )


def score_government_bid(corp: Corporation, tender: GovTender, bid: TenderBid) -> float:
    if not corp or not tender or not bid or bid.annual_price <= 0:
        return 0.0

    technical = float(corp.tech_rating + bid.technical_offer) / 2.0
    price_score = float(tender.annual_budget) / float(bid.annual_price) * 100.0
    price_score = max(0.0, min(120.0, price_score))

    presence = 0.0
    for div in corp.divisions:
        if div.country_id == tender.country_id:
            presence = 5.0
            if div.sector_id == tender.sector_id:
                presence = 10.0
                break

    prep = min(5.0, float(bid.preparation_spend) / float(max(1, tender.annual_budget)) * 250.0)
    score = technical * 0.35 + float(corp.gov_access) * 0.20 + float(corp.security_rating) * 0.15 + price_score * 0.20 + presence + prep

    if corp.tech_rating < tender.required_tech_rating:
        score -= float(tender.required_tech_rating - corp.tech_rating) * 0.8

    return round(max(0.0, score), 1)
