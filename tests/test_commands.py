"""Unit tests for player commands."""
from hegemon.app.app import App
from hegemon.app.commands import (
    InvestCapexCommand, SetPricingStrategyCommand, TakeBankLoanCommand,
    RepayBankLoanCommand, DepositTrustFundCommand, FoundHoldingCompanyCommand
)


def test_command_capex_and_pricing():
    app = App()
    app.new_game(seed=555)
    player_corp = app.world.get_player_corp()
    div = player_corp.divisions[0]
    init_cash = player_corp.cash
    init_quality = div.quality_rating

    app.dispatch(InvestCapexCommand(division_id=div.id, amount=2_000_000))
    assert player_corp.cash == init_cash - 2_000_000
    assert div.quality_rating > init_quality

    app.dispatch(SetPricingStrategyCommand(division_id=div.id, strategy="Premium (Alta Margem)"))
    assert div.pricing_strategy == "Premium (Alta Margem)"


def test_command_bank_loan_and_repay():
    app = App()
    app.new_game(seed=555)
    player_corp = app.world.get_player_corp()
    init_cash = player_corp.cash

    app.dispatch(TakeBankLoanCommand(bank_id="bank_seraphis", amount=10_000_000))
    assert player_corp.cash == init_cash + 10_000_000
    assert len(player_corp.debt_facilities) == 1

    debt_id = player_corp.debt_facilities[0].id
    app.dispatch(RepayBankLoanCommand(debt_id=debt_id, amount=4_000_000))
    assert player_corp.cash == init_cash + 6_000_000
    assert player_corp.debt_facilities[0].principal == 6_000_000


def test_command_dynasty_trust_and_holding():
    app = App()
    app.new_game(seed=555)
    player = app.world.get_player()
    fam = app.world.get_player_family()
    init_wealth = player.wealth
    init_trust = fam.trust_fund_cash

    app.dispatch(DepositTrustFundCommand(amount=5_000_000))
    assert player.wealth == init_wealth - 5_000_000
    assert fam.trust_fund_cash == init_trust + 5_000_000

    app.dispatch(FoundHoldingCompanyCommand(name="Vance Holdings Ltd"))
    assert fam.holding is not None
    assert fam.holding.name == "Vance Holdings Ltd"
