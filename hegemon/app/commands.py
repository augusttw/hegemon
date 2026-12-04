"""Player-initiated command definitions and execution logic."""
from typing import Any
from hegemon.domain.models import Division, Product, RDProject, IntelOperation, DebtLine, TenderBid, HoldingCompany


class Command:
    """Base interface for player commands."""
    def execute(self, app: Any) -> None:
        raise NotImplementedError


class InvestCapexCommand(Command):
    """Invests corporate cash into upgrading division capacity and quality."""
    def __init__(self, division_id: str, amount: int):
        self.division_id = division_id
        self.amount = amount

    def execute(self, app: Any) -> None:
        corp = app.world.get_player_corp()
        if not corp:
            raise ValueError("Corporação do jogador não encontrada.")
        if corp.cash < self.amount:
            raise ValueError(f"Caixa insuficiente: tem ${corp.cash:,}, necessário ${self.amount:,}")

        div = next((d for d in corp.divisions if d.id == self.division_id), None)
        if not div:
            raise ValueError("Divisão não encontrada.")

        corp.cash -= self.amount
        quality_gain = float(self.amount) / 10_000_000.0 * 2.0
        div.quality_rating = min(100.0, div.quality_rating + quality_gain)
        div.tech_advantage = min(100.0, div.tech_advantage + quality_gain * 0.8)
        div.employee_count += int(self.amount // 500_000)
        app.last_feedback = f"Investimento de ${self.amount:,} aplicado com sucesso em {div.name}."


class SetPricingStrategyCommand(Command):
    """Modifies division pricing strategy."""
    def __init__(self, division_id: str, strategy: str):
        self.division_id = division_id
        self.strategy = strategy

    def execute(self, app: Any) -> None:
        corp = app.world.get_player_corp()
        if not corp:
            raise ValueError("Corporação do jogador não encontrada.")
        div = next((d for d in corp.divisions if d.id == self.division_id), None)
        if not div:
            raise ValueError("Divisão não encontrada.")

        div.pricing_strategy = self.strategy
        app.last_feedback = f"Estratégia de preços de {div.name} ajustada para '{self.strategy}'."


class TakeBankLoanCommand(Command):
    """Draws a new credit line facility from an international banking institution."""
    def __init__(self, bank_id: str, amount: int):
        self.bank_id = bank_id
        self.amount = amount

    def execute(self, app: Any) -> None:
        corp = app.world.get_player_corp()
        if not corp:
            raise ValueError("Corporação do jogador não encontrada.")

        from hegemon.domain.models import get_available_banks
        banks = get_available_banks()
        bank = next((b for b in banks if b.id == self.bank_id), None)
        if not bank:
            raise ValueError("Instituição bancária não encontrada.")

        max_cap = corp.max_borrowing_capacity()
        if corp.total_debt + self.amount > max_cap:
            raise ValueError(f"Limite de crédito excedido. Capacidade máxima: ${max_cap:,}")

        rate = bank.base_rate
        debt = DebtLine(
            id=f"debt_{self.bank_id}_{app.calendar.total_weeks}",
            creditor_name=bank.name,
            creditor_id=bank.id,
            principal=self.amount,
            interest_rate=rate,
            maturity_weeks=156,
            credit_rating=corp.evaluate_credit_rating()
        )
        corp.debt_facilities.append(debt)
        corp.cash += self.amount
        corp.recalculate_valuation()
        app.last_feedback = f"Financiamento de ${self.amount:,} aprovado com sucesso junto a {bank.name} (Taxa: {rate*100:.1f}% a.a.)."


class RepayBankLoanCommand(Command):
    """Repays principal of an existing corporate debt line."""
    def __init__(self, debt_id: str, amount: int):
        self.debt_id = debt_id
        self.amount = amount

    def execute(self, app: Any) -> None:
        corp = app.world.get_player_corp()
        if not corp:
            raise ValueError("Corporação não encontrada.")
        if corp.cash < self.amount:
            raise ValueError(f"Caixa insuficiente: ${corp.cash:,}")

        debt = next((d for d in corp.debt_facilities if d.id == self.debt_id), None)
        if not debt:
            raise ValueError("Linha de crédito não encontrada.")

        repay = min(self.amount, debt.principal)
        debt.principal -= repay
        corp.cash -= repay
        if debt.principal <= 0:
            corp.debt_facilities.remove(debt)
        corp.recalculate_valuation()
        app.last_feedback = f"Amortização de ${repay:,} efetuada na linha de {debt.creditor_name}."


class StartRDProjectCommand(Command):
    """Initiates an R&D research project."""
    def __init__(self, tech_id: str):
        self.tech_id = tech_id

    def execute(self, app: Any) -> None:
        corp = app.world.get_player_corp()
        if not corp:
            raise ValueError("Corporação não encontrada.")
        if corp.has_unlocked_tech(self.tech_id):
            raise ValueError("Tecnologia já pesquisada.")
        if any(p.tech_id == self.tech_id for p in corp.active_rd_projects):
            raise ValueError("Projeto já em andamento.")

        tech = app.content.get_tech(self.tech_id)
        if not tech:
            raise ValueError("Tecnologia não encontrada no compêndio.")

        duration = tech.get("duration_weeks", 24)
        cost = tech.get("cost", 10_000_000)
        weekly = cost // duration

        corp.active_rd_projects.append(RDProject(
            id=f"rd_{corp.id}_{tech['id']}",
            tech_id=tech["id"],
            tech_name=tech.get("name", "Inovação"),
            sector_id=tech.get("sector") or tech.get("sector_id", "ai"),
            total_weeks=duration,
            remaining_weeks=duration,
            weekly_funding=weekly
        ))
        app.last_feedback = f"Iniciada pesquisa em '{tech.get('name')}' (Duração: {duration} semanas, ${weekly:,}/sem)."


class StartIntelOperationCommand(Command):
    """Launches a covert intelligence operation."""
    def __init__(self, op_type: str, target_id: str):
        self.op_type = op_type
        self.target_id = target_id

    def execute(self, app: Any) -> None:
        corp = app.world.get_player_corp()
        if not corp:
            raise ValueError("Corporação não encontrada.")

        target = app.world.corporations.get(self.target_id)
        target_name = target.name if target else self.target_id

        weekly_cost = 250_000
        op = IntelOperation(
            id=f"op_{app.calendar.total_weeks}_{len(app.world.intel_operations)+1}",
            corp_id=corp.id,
            type=self.op_type,
            target_id=self.target_id,
            target_name=target_name,
            weekly_cost=weekly_cost,
            duration_weeks=8,
            success_rate=65,
            exposure_risk=20
        )
        app.world.intel_operations.append(op)
        app.last_feedback = f"Operação de {self.op_type} contra {target_name} iniciada com sucesso."


class SubmitTenderBidCommand(Command):
    """Submits a competitive bid in a public procurement auction."""
    def __init__(self, tender_id: str, annual_price: int, prep_spend: int, strategy: str):
        self.tender_id = tender_id
        self.annual_price = annual_price
        self.prep_spend = prep_spend
        self.strategy = strategy

    def execute(self, app: Any) -> None:
        corp = app.world.get_player_corp()
        if not corp:
            raise ValueError("Corporação não encontrada.")
        tender = next((t for t in app.world.gov_tenders if t.id == self.tender_id), None)
        if not tender or tender.status != "Aberta":
            raise ValueError("Licitação não encontrada ou não está aberta.")
        if corp.cash < self.prep_spend:
            raise ValueError(f"Caixa insuficiente para despesas de preparação: ${corp.cash:,}")

        corp.cash -= self.prep_spend
        tender.player_bid = TenderBid(
            corp_id=corp.id,
            corp_name=corp.name,
            strategy=self.strategy,
            annual_price=self.annual_price,
            preparation_spend=self.prep_spend,
            technical_offer=corp.tech_rating
        )
        app.last_feedback = f"Proposta de ${self.annual_price:,}/ano submetida com sucesso na licitação '{tender.title}'."


class DepositTrustFundCommand(Command):
    """Transfers personal wealth into the dynastic family trust fund."""
    def __init__(self, amount: int):
        self.amount = amount

    def execute(self, app: Any) -> None:
        player = app.world.get_player()
        fam = app.world.get_player_family()
        if not player or not fam:
            raise ValueError("Jogador ou família não encontrada.")
        if player.wealth < self.amount:
            raise ValueError(f"Patrimônio pessoal insuficiente: ${player.wealth:,}")

        player.wealth -= self.amount
        fam.deposit_trust(self.amount)
        app.last_feedback = f"Aporte de ${self.amount:,} realizado no Fundo Fiduciário da Casa {fam.surname}."


class FoundHoldingCompanyCommand(Command):
    """Establishes a dynastic holding company to lock voting power."""
    def __init__(self, name: str, voting_policy: str = "Unânime"):
        self.name = name
        self.voting_policy = voting_policy

    def execute(self, app: Any) -> None:
        player = app.world.get_player()
        fam = app.world.get_player_family()
        if not player or not fam:
            raise ValueError("Jogador ou família não encontrada.")
        if fam.holding is not None:
            raise ValueError("A dinastia já possui uma holding estruturada.")
        if fam.trust_fund_cash < 5_000_000:
            raise ValueError("Fundação de holding exige ao menos $5M no fundo fiduciário.")

        fam.trust_fund_cash -= 5_000_000
        fam.holding = HoldingCompany(
            id=f"holding_{fam.id}",
            name=self.name,
            chair_person_id=player.id,
            voting_policy=self.voting_policy,
            jurisdiction_id=fam.origin_country_id,
            governance_cohesion=85,
            founded_year=app.calendar.year
        )
        app.last_feedback = f"Holding Company '{self.name}' constituída formalmente pela Casa {fam.surname}."


class ChooseSituationOptionCommand(Command):
    """Executes player choice on a multi-turn emergent dilemma."""
    def __init__(self, situation_id: str, option_id: str):
        self.situation_id = situation_id
        self.option_id = option_id

    def execute(self, app: Any) -> None:
        sit = app.world.active_situations.get(self.situation_id)
        if not sit:
            raise ValueError("Situação não encontrada.")

        opt = next((o for o in sit.options if o.id == self.option_id), None)
        if not opt:
            raise ValueError("Opção de escolha inválida.")

        from hegemon.sim.situations import apply_situation_option_effects
        apply_situation_option_effects(app.world, opt, sit, app.calendar, app.prng)
        app.world.pending_situation = None
        app.last_feedback = f"Decisão implementada: {opt.label}"
