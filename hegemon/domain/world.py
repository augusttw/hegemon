"""World state container and high-level query helpers."""
from pydantic import BaseModel, Field
from hegemon.domain.models import (
    Person, Family, Corporation, Market, Economy, Country, DiplomaticRelation,
    Parliament, MediaHouse, MediaCampaign, IssueSalience, IntelAgency, IntelOperation,
    GovTender, GovContract, LobbyCampaign, NewsArticle, ChronicleEntry,
    NemesisProfile, StockHolding, Relationship, Meeting, Rumor,
    InstitutionalFund, StockOrder, ShortPosition, SupplyChainNode, SupplyContract,
    MergerDeal, HostileTenderOffer, HeirTraining, DynasticMarriageOffer, DynastyScandal,
    CovertHeistResult, GameEvent, HegemonStatus, Campaign, AlertRule, StrategicAlert, TutorialState
)
from hegemon.domain.situation import Situation


class World(BaseModel):
    """The complete simulated universe."""
    seed: int = 42
    scenario_id: str = "scenario_sandbox"
    player_person_id: str = ""
    player_corp_id: str = ""
    player_family_id: str = ""

    people: dict[str, Person] = Field(default_factory=dict)
    families: dict[str, Family] = Field(default_factory=dict)
    corporations: dict[str, Corporation] = Field(default_factory=dict)
    markets: dict[str, Market] = Field(default_factory=dict)
    economies: dict[str, Economy] = Field(default_factory=dict)
    countries: dict[str, Country] = Field(default_factory=dict)
    diplomacy: dict[str, DiplomaticRelation] = Field(default_factory=dict)
    parliaments: dict[str, Parliament] = Field(default_factory=dict)
    media_houses: dict[str, MediaHouse] = Field(default_factory=dict)
    media_campaigns: list[MediaCampaign] = Field(default_factory=list)
    issue_salience: dict[str, IssueSalience] = Field(default_factory=dict)
    intel_agencies: dict[str, IntelAgency] = Field(default_factory=dict)
    relationships: dict[str, Relationship] = Field(default_factory=dict)

    gov_tenders: list[GovTender] = Field(default_factory=list)
    gov_contracts: list[GovContract] = Field(default_factory=list)
    institutional_funds: dict[str, InstitutionalFund] = Field(default_factory=dict)
    stock_orders: list[StockOrder] = Field(default_factory=list)
    short_positions: list[ShortPosition] = Field(default_factory=list)
    supply_chains: dict[str, SupplyChainNode] = Field(default_factory=dict)
    supply_contracts: list[SupplyContract] = Field(default_factory=list)
    executive_market: list[str] = Field(default_factory=list)
    merger_deals: dict[str, MergerDeal] = Field(default_factory=dict)
    alert_rules: list[AlertRule] = Field(default_factory=list)
    strategic_alerts: list[StrategicAlert] = Field(default_factory=list)
    tutorial: TutorialState = Field(default_factory=TutorialState)
    insider_trading_risk: int = 0

    active_situations: dict[str, Situation] = Field(default_factory=dict)
    resolved_situations: list[Situation] = Field(default_factory=list)
    rumors: list[Rumor] = Field(default_factory=list)
    hegemon_status: HegemonStatus = Field(default_factory=HegemonStatus)
    nemesis: NemesisProfile | None = None
    hostile_takeovers: list[HostileTenderOffer] = Field(default_factory=list)
    heir_trainings: dict[str, HeirTraining] = Field(default_factory=dict)
    marriage_offers: list[DynasticMarriageOffer] = Field(default_factory=list)
    active_scandals: list[DynastyScandal] = Field(default_factory=list)
    covert_heist_reports: list[CovertHeistResult] = Field(default_factory=list)

    intel_operations: list[IntelOperation] = Field(default_factory=list)
    lobby_campaigns: list[LobbyCampaign] = Field(default_factory=list)
    news_articles: list[NewsArticle] = Field(default_factory=list)
    chronicle: list[ChronicleEntry] = Field(default_factory=list)
    campaign: Campaign | None = None

    pending_event: GameEvent | None = None
    pending_situation: Situation | None = None
    pending_meeting: Meeting | None = None
    game_over: bool = False
    game_over_reason: str = ""

    def get_player(self) -> Person | None:
        if not self.player_person_id:
            return None
        return self.people.get(self.player_person_id)

    def get_player_corp(self) -> Corporation | None:
        if not self.player_corp_id:
            return None
        return self.corporations.get(self.player_corp_id)

    def get_player_family(self) -> Family | None:
        if not self.player_family_id:
            return None
        return self.families.get(self.player_family_id)

    def get_player_intel(self) -> IntelAgency:
        if self.player_corp_id not in self.intel_agencies:
            self.intel_agencies[self.player_corp_id] = IntelAgency(corp_id=self.player_corp_id)
        return self.intel_agencies[self.player_corp_id]

    def get_relationship(self, p1: str, p2: str) -> Relationship:
        key = f"{min(p1, p2)}_{max(p1, p2)}"
        if key not in self.relationships:
            self.relationships[key] = Relationship(person_a_id=p1, person_b_id=p2)
        return self.relationships[key]

    def get_holdings_for_entity(self, entity_id: str) -> list[StockHolding]:
        """Calculates all equity holdings held by a specific person or corp."""
        holdings = []
        for corp in self.corporations.values():
            if corp.is_bankrupt or corp.total_shares <= 0:
                continue
            shares = corp.cap_table.get(entity_id, 0)
            if shares > 0:
                pct = (shares / corp.total_shares) * 100.0
                mkt_val = int(shares * corp.share_price)
                div_yield = 0.0
                if corp.valuation > 0 and corp.dividends_paid > 0:
                    div_yield = (corp.dividends_paid / corp.valuation) * 100.0
                div_total = int(corp.dividends_paid * (shares / corp.total_shares))
                holdings.append(StockHolding(
                    corp_id=corp.id,
                    corp_name=corp.name,
                    ticker=corp.ticker,
                    shares=shares,
                    percentage=pct,
                    current_price=corp.share_price,
                    market_value=mkt_val,
                    annual_dividend_yield=div_yield,
                    annual_dividend_total=div_total,
                    is_public=corp.is_publicly_traded,
                    is_controlling=pct >= 50.0
                ))
        holdings.sort(key=lambda h: h.market_value, reverse=True)
        return holdings

    def get_net_worth(self, person_id: str) -> int:
        p = self.people.get(person_id)
        if not p:
            return 0
        total = p.wealth
        for h in self.get_holdings_for_entity(person_id):
            total += h.market_value
        return total

    def add_news(self, date_str: str, category: str, headline: str, body: str, publisher: str = "Global Financial Herald", week: int = 0, year: int = 2030) -> None:
        self.news_articles.insert(0, NewsArticle(
            week=week,
            year=year,
            date_str=date_str,
            category=category,
            headline=headline,
            body=body,
            publisher=publisher
        ))
        if len(self.news_articles) > 100:
            self.news_articles = self.news_articles[:100]

    def add_chronicle(self, year: int, week: int, date_str: str, title: str, description: str, category: str = "Marcos") -> None:
        self.chronicle.insert(0, ChronicleEntry(
            year=year,
            week=week,
            date_str=date_str,
            title=title,
            description=description,
            category=category
        ))
        if len(self.chronicle) > 100:
            self.chronicle = self.chronicle[:100]

    def add_strategic_alert(self, severity: str, message: str, week: int) -> None:
        self.strategic_alerts.insert(0, StrategicAlert(
            id=f"alert_{week}_{len(self.strategic_alerts)+1}",
            severity=severity,
            message=message,
            week=week
        ))
        if len(self.strategic_alerts) > 40:
            self.strategic_alerts = self.strategic_alerts[:40]
