"""Nemesis arch-rival dynamics, hostile schemes, and counter-measures."""
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle
from hegemon.core.rng import PRNG
from hegemon.domain.models import Corporation, NemesisProfile
from hegemon.domain.world import World


def get_hostility_level(score: int) -> str:
    if score >= 85:
        return "Inimigo Mortal"
    if score >= 65:
        return "Rival Agressivo"
    if score >= 40:
        return "Adversário Comercial"
    return "Concorrente Prudente"


def process_nemesis_and_rivalries(w: World, cal: GameDate, prng: PRNG, content: ContentBundle) -> None:
    """Updates nemesis dynamic schemes, hostility, and retaliation moves."""
    player_corp = w.get_player_corp()
    if not player_corp:
        return

    if w.nemesis is None or w.nemesis.is_defeated:
        w.nemesis = find_or_spawn_nemesis(w, player_corp, prng)

    nemesis = w.nemesis
    if not nemesis:
        return

    rival_corp = w.corporations.get(nemesis.arch_rival_corp_id)
    if not rival_corp or rival_corp.is_bankrupt:
        nemesis.is_defeated = True
        w.add_news(
            date_str=cal.formatted(),
            category="Império Corporativo",
            headline=f"Queda do Rival: {nemesis.arch_rival_corp_name} é Derrotada",
            body=f"O CEO {nemesis.ceo_name} perdeu o controle dos seus ativos após sucessivas derrotas no mercado.",
            publisher="Global Financial Herald",
            week=cal.week,
            year=cal.year
        )
        w.add_chronicle(
            year=cal.year,
            week=cal.week,
            date_str=cal.formatted(),
            title="Rival Derrotado",
            description=f"Vitória definitiva sobre a nêmesis {nemesis.arch_rival_corp_name} ({nemesis.ceo_name}).",
            category="Conquista"
        )
        w.nemesis = find_or_spawn_nemesis(w, player_corp, prng)
        return

    nemesis.weeks_active += 1
    nemesis.hostility_level = get_hostility_level(nemesis.rivalry_score)

    overlap_count = sum(1 for p_div in player_corp.divisions if rival_corp.find_division_by_sector(p_div.sector_id) is not None)
    friction = overlap_count * 5
    if player_corp.valuation > rival_corp.valuation:
        friction += 8
    if rival_corp.valuation > player_corp.valuation * 2:
        friction -= 5

    nemesis.rivalry_score = max(15, min(100, nemesis.rivalry_score + (friction - 10) // 10))

    if nemesis.scheme_progress_weeks < nemesis.scheme_total_weeks:
        nemesis.scheme_progress_weeks += 1
    else:
        execute_nemesis_scheme(w, nemesis, player_corp, rival_corp, cal, prng)
        plan_next_nemesis_scheme(nemesis, player_corp, rival_corp, prng)


def find_or_spawn_nemesis(w: World, player_corp: Corporation, prng: PRNG) -> NemesisProfile | None:
    best_corp = None
    highest_overlap = -1

    for c_id, c in sorted(w.corporations.items()):
        if c.id == player_corp.id or c.is_bankrupt:
            continue
        overlap = sum(1 for p_div in player_corp.divisions if c.find_division_by_sector(p_div.sector_id) is not None)
        if overlap > highest_overlap:
            highest_overlap = overlap
            best_corp = c

    if not best_corp:
        return None

    ceo = w.people.get(best_corp.ceo_id)
    return NemesisProfile(
        arch_rival_corp_id=best_corp.id,
        arch_rival_corp_name=best_corp.name,
        ceo_person_id=ceo.id if ceo else "",
        ceo_name=ceo.full_name if ceo else "CEO Rival",
        rivalry_score=55,
        hostility_level="Adversário Comercial",
        scheme_progress_weeks=0,
        scheme_total_weeks=20,
        active_scheme_title="Guerra de Preços e Alavancagem de Talentos",
        active_scheme_desc=f"{best_corp.name} planeja lançar uma ofensiva comercial agressiva para enfraquecer suas margens de lucro."
    )


def execute_nemesis_scheme(w: World, nemesis: NemesisProfile, player_corp: Corporation, rival_corp: Corporation, cal: GameDate, prng: PRNG) -> None:
    """Executes a completed rival hostile scheme against the protagonist."""
    scheme = nemesis.active_scheme_title
    if "Preços" in scheme:
        # Price war hit
        player_corp.public_trust = max(20, player_corp.public_trust - 5)
        for div in player_corp.divisions:
            div.pricing_strategy = "Agressivo (Guerra de Preços)"
        w.add_strategic_alert("Aviso", f"{rival_corp.name} deflagrou uma ofensiva comercial agressiva.", cal.week)
    elif "Fornecedores" in scheme:
        # Supply chain squeeze
        for div in player_corp.divisions:
            div.capacity_utilization = max(40.0, div.capacity_utilization - 15.0)
        w.add_strategic_alert("Crítico", f"{rival_corp.name} comprou lotes prioritários dos seus fornecedores.", cal.week)
    elif "Talentos" in scheme:
        # Executive poaching pressure
        player_corp.tech_rating = max(30, player_corp.tech_rating - 4)
        w.add_strategic_alert("Aviso", f"{rival_corp.name} assediou seus engenheiros e diretores com bônus agressivos.", cal.week)


def plan_next_nemesis_scheme(nemesis: NemesisProfile, player_corp: Corporation, rival_corp: Corporation, prng: PRNG) -> None:
    schemes = [
        ("Guerra de Preços Predatória", "O rival corta preços abaixo do custo para esmagar sua margem."),
        ("Aquisição de Fornecedores Estratégicos", "O rival mobiliza capital para monopolizar insumos industriais."),
        ("Campanha Difamatória nos Meios de Comunicação", "O rival patrocina editoriais negativos para abalar sua credibilidade."),
        ("Alavancagem de Talentos e Poaching", "O rival oferece contratos milionários para atrair seus melhores executivos.")
    ]
    title, desc = prng.choice(schemes)
    nemesis.active_scheme_title = title
    nemesis.active_scheme_desc = desc
    nemesis.scheme_progress_weeks = 0
    nemesis.scheme_total_weeks = prng.randint(16, 28)
