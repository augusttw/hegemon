"""Emergent situation and dynamic dilemma domain models."""
from pydantic import BaseModel, Field


class SituationActor(BaseModel):
    """Actors actively participating in a situation."""
    person_id: str = ""
    person_name: str = ""
    corp_id: str = ""
    corp_name: str = ""
    role_title: str = ""
    stance: str = "Neutro"  # Aliado, Hostil, Neutro, Exigente, Chantagista, Oportunista


class SituationOptionEffects(BaseModel):
    """Systemic changes applied when an option is selected."""
    cost: int = 0
    cash_gain: int = 0
    prestige_delta: int = 0
    public_trust_delta: int = 0
    gov_access_delta: int = 0
    health_delta: int = 0
    tech_bonus: int = 0
    margin_delta: float = 0.0
    board_approval_delta: int = 0
    counter_intel_gain: int = 0
    debt_delta: int = 0
    market_share_delta: float = 0.0
    target_trust_delta: int = 0
    target_rivalry_delta: int = 0
    trigger_situation_type: str = ""
    trigger_memory_type: str = ""
    acquire_division_id: str = ""
    hire_person_id: str = ""
    fire_person_id: str = ""
    target_corp_id: str = ""
    oust_ceo: bool = False
    new_ceo_id: str = ""
    stock_transfer_from: str = ""
    stock_transfer_to: str = ""
    stock_transfer_shares: int = 0
    dilute_rival_pct: float = 0.0


class SituationOption(BaseModel):
    """A strategic choice presented to the player."""
    id: str
    label: str
    description: str
    requirements_text: str = ""
    min_cash: int = 0
    min_gov_access: int = 0
    min_prestige: int = 0
    min_counter_intel: int = 0
    risk_pct: int = 0  # 0 to 100
    risk_consequence: str = ""
    delay_weeks: int = 0
    effects: SituationOptionEffects = Field(default_factory=SituationOptionEffects)
    narrative_outcome: str = ""
    fail_narrative: str = ""


class Situation(BaseModel):
    """Multi-turn dynamic dilemma or systemic opportunity."""
    id: str
    type: str
    title: str
    category: str = "Corporativo"  # Corporativo, Político, Dinastia, Inteligência, Mercado, Oportunidade, Crise
    stage: int = 1
    max_stages: int = 1
    created_week: int = 0
    deadline_weeks: int = 4
    weeks_elapsed: int = 0
    actors: list[SituationActor] = Field(default_factory=list)
    context: str = ""
    known_info: list[str] = Field(default_factory=list)
    uncertain_info: list[str] = Field(default_factory=list)
    options: list[SituationOption] = Field(default_factory=list)
    selected_option_id: str = ""
    is_resolved: bool = False
    resolution_summary: str = ""
    next_trigger_type: str = ""
    next_trigger_delay: int = 0

    @property
    def remaining_weeks(self) -> int:
        return max(0, self.deadline_weeks - self.weeks_elapsed)

    def advance_progress(self) -> bool:
        """Returns True if deadline breached."""
        self.weeks_elapsed += 1
        return self.weeks_elapsed >= self.deadline_weeks

    def progress_advances(self) -> bool:
        """Alias for advance_progress()."""
        return self.advance_progress()

    def format_actors_summary(self) -> str:
        if not self.actors:
            return "Nenhum ator explícito"
        parts = []
        for a in self.actors:
            name = a.person_name or a.corp_name or "Desconhecido"
            parts.append(f"{name} ({a.role_title} • {a.stance})")
        return ", ".join(parts)
