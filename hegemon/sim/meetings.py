"""Bilateral meetings, dialogue negotiation, and topic resolution engine."""
from hegemon.core.calendar import GameDate
from hegemon.core.rng import PRNG
from hegemon.domain.models import Meeting, AgendaTopic
from hegemon.domain.situation import SituationOptionEffects
from hegemon.domain.world import World


def generate_meeting(w: World, target_person_id: str) -> Meeting | None:
    """Creates a structured agenda for personal bilateral dialogue."""
    target = w.people.get(target_person_id)
    player = w.get_player()
    if not target or not player:
        return None

    rel = w.get_relationship(player.id, target.id)
    trust = rel.trust
    respect = rel.respect
    loyalty = rel.loyalty

    target_corp_name = "Governo / Independente"
    if target.employer_corp_id in w.corporations:
        target_corp_name = w.corporations[target.employer_corp_id].name

    topics = []
    if "Primeiro-Ministro" in target.role or "Ministro" in target.role or "Político" in target.role:
        topics = [
            AgendaTopic(
                id="top_pol_reg",
                title="Marco Regulatório & Salvaguardas para o Setor",
                description="Pleiteia regras concorrenciais equilibradas e proteção contra interferências excessivas.",
                cost=2_000_000,
                success_rate=65 + (trust // 4),
                effects_summary="+10 Acesso Governamental, +5 Confiança Política",
                effects=SituationOptionEffects(cost=2_000_000, gov_access_delta=10),
                success_narrative=f"{target.full_name} acolheu seus apontamentos técnicos e prometeu revisar a redação da minuta.",
                fail_narrative=f"{target.full_name} manteve postura cética e afirmou que o interesse público prevalecerá."
            ),
            AgendaTopic(
                id="top_pol_contract",
                title="Contratos Governamentais & Parcerias Estratégicas",
                description="Negocia canais prioritários para fornecimento em licitações e infraestrutura pública.",
                cost=5_000_000,
                success_rate=55 + (trust // 3),
                effects_summary="+15 Acesso a Licitações, +5 Prestígio",
                effects=SituationOptionEffects(cost=5_000_000, gov_access_delta=15, prestige_delta=5),
                success_narrative=f"{target.full_name} sinalizou apoio institucional aos seus projetos industriais.",
                fail_narrative=f"{target.full_name} esquivou-se de compromissos diretos, citando rigidez fiscal."
            )
        ]
    elif "CEO" in target.role or "Diretor" in target.role:
        topics = [
            AgendaTopic(
                id="top_biz_alliance",
                title="Pacto de Não-Agressão Comercial & Parceria",
                description="Propõe estabilidade concorrencial nos mercados compartilhados para conter guerras de preços.",
                cost=1_000_000,
                success_rate=60 + (trust // 3),
                effects_summary="+5 Margem Operacional, +15 Confiança Mútua",
                effects=SituationOptionEffects(cost=1_000_000, margin_delta=0.02, target_trust_delta=15),
                success_narrative=f"{target.full_name} concordou em manter disciplina de preços e canais abertos de diálogo.",
                fail_narrative=f"{target.full_name} rejeitou o pacto, reafirmando disposição de disputa agressiva."
            ),
            AgendaTopic(
                id="top_biz_synergy",
                title="Consórcio em Pesquisa & Desenvolvimento Conjunto",
                description="Compartilha custos de projetos de inovação avançada entre as duas corporações.",
                cost=4_000_000,
                success_rate=50 + (respect // 3),
                effects_summary="+8 P&D, +5 Qualidade Tecnológica",
                effects=SituationOptionEffects(cost=4_000_000, tech_bonus=8),
                success_narrative=f"{target.full_name} autorizou a criação de um laboratório conjunto de inovação.",
                fail_narrative=f"{target.full_name} preferiu manter desenvolvimento tecnológico interno exclusivo."
            )
        ]
    else:
        topics = [
            AgendaTopic(
                id="top_gen_reputation",
                title="Alinhamento Dinástico & Fortalecimento de Vínculos",
                description="Cultiva a relação pessoal por meio de patrocínios conjuntos e laços de influência.",
                cost=500_000,
                success_rate=75,
                effects_summary="+10 Confiança Pessoal, +5 Respeito",
                effects=SituationOptionEffects(cost=500_000, target_trust_delta=10),
                success_narrative=f"{target.full_name} expressou grande apreço pela sua visão e liderança familiar.",
                fail_narrative=f"{target.full_name} manteve-se reservado."
            )
        ]

    return Meeting(
        id=f"meet_{player.id}_{target.id}",
        target_person_id=target.id,
        target_person_name=target.full_name,
        target_role=target.role,
        target_corp_name=target_corp_name,
        relationship_score=trust,
        trust=trust,
        respect=respect,
        loyalty=loyalty,
        location="Gabinete Executivo Reservado",
        context=f"Encontro reservado a portas fechadas com {target.full_name} ({target.position_title}).",
        topics=topics,
        max_selectable=2
    )


def conclude_meeting(w: World, m: Meeting, cal: GameDate, prng: PRNG) -> None:
    """Evaluates the outcomes of selected agenda topics in a meeting."""
    player = w.get_player()
    player_corp = w.get_player_corp()
    target = w.people.get(m.target_person_id)

    narratives = []
    for topic_id in m.selected_topic_ids:
        topic = next((t for t in m.topics if t.id == topic_id), None)
        if not topic:
            continue

        roll = prng.randint(0, 100)
        success = roll <= topic.success_rate

        if success:
            narratives.append(f"✓ [{topic.title}]: {topic.success_narrative}")
            eff = topic.effects
            if eff.cost > 0 and player_corp and player_corp.cash >= eff.cost:
                player_corp.cash -= eff.cost
            if eff.gov_access_delta != 0 and player_corp:
                player_corp.gov_access = min(100, player_corp.gov_access + eff.gov_access_delta)
            if eff.tech_bonus != 0 and player_corp:
                player_corp.tech_rating = min(100, player_corp.tech_rating + eff.tech_bonus)
            if eff.target_trust_delta != 0 and target and player:
                rel = w.get_relationship(player.id, target.id)
                rel.trust = max(-100, min(100, rel.trust + eff.target_trust_delta))
        else:
            narratives.append(f"✗ [{topic.title}]: {topic.fail_narrative}")

    m.outcome_narrative = narratives
    m.is_concluded = True
