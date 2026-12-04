# Data Formats & Schemas

Save schema version 7 adds the legislative pipeline and criminal justice state. Version 6 adds narrative history/arcs, intercompany service contracts, hidden slush funds, related-party governance risk, embezzlement exposure and career state. Version 5 added the narrative director, scheduled consequence chains and arc state. Version 4 added serialized exchange orders and positions, supply contracts, media campaigns, executive contracts, merger pipelines, family holdings, strategic alert rules, tutorial state and insider-trading exposure. Older saves load with empty collections and receive deterministic subsystem initialization.

## 1. Countries (`content/countries/countries.json`)
```json
[
  {
    "id": "aethelgard",
    "name": "Aethelgard Union",
    "tag": "ATH",
    "capital": "Valoria",
    "population": 142000000,
    "gdp": 6800000000000,
    "base_tax_rate": 0.28,
    "base_interest_rate": 0.035,
    "culture": "Aethelgardian",
    "stability": 82,
    "key_sectors": ["semiconductors", "ai", "biotech"]
  }
]
```

## 2. Sectors (`content/sectors/sectors.json`)
```json
[
  {
    "id": "semiconductors",
    "name": "Semiconductors & Microchips",
    "capital_intensity": 0.85,
    "tech_dependency": 0.95,
    "base_margin": 0.32,
    "base_volatility": 0.25,
    "supply_chain_dependency": ["mining_rare_earths", "energy"]
  }
]
```

## 3. Technologies (`content/technologies/technologies.json`)
```json
[
  {
    "id": "tech_neuromorphic_chips",
    "name": "Neuromorphic Computing",
    "sector": "semiconductors",
    "tier": 2,
    "research_cost": 450000000,
    "required_scientists": 150,
    "prerequisites": ["tech_advanced_photolithography"],
    "cost_reduction_pct": 18,
    "quality_bonus_pct": 25
  }
]
```

## 4. Events (`content/events/*.json`)
```json
[
  {
    "id": "evt_corp_whistleblower",
    "title": "Internal Whistleblower Leak",
    "category": "corporate",
    "trigger": {
      "min_player_revenue": 1000000000,
      "counter_intel_below": 40
    },
    "mtth_weeks": 104,
    "choices": [
      {
        "id": "settle_quietly",
        "label": "Pay confidential settlement ($50M)",
        "effects": {
          "cost": 50000000,
          "reputation_loss": 5,
          "secrecy_preserved": true
        }
      },
      {
        "id": "fight_in_court",
        "label": "Aggressively counter-sue in court",
        "effects": {
          "legal_cost": 15000000,
          "public_trust_loss": 18,
          "board_tension": 12
        }
      }
    ]
  }
]
```

## 5. Scenario Mandates (`content/scenarios/scenarios.json`)

Scenario bootstraps define both operating identity and executable long-term requirements:

```json
{
  "id": "scenario_corporate_prodigy",
  "starting_sector_id": "ai",
  "player_role": "cto",
  "starting_ownership_pct": 28,
  "starting_weekly_revenue": 12000000,
  "starting_profit_margin": 0.20,
  "starting_tech_rating": 92,
  "objectives": [
    {
      "id": "prodigy_control",
      "title": "Conquistar o Controle Acionário",
      "requirements": [
        {"metric": "player_ownership", "operator": "at_least", "target": 51, "label": "Participação pessoal"}
      ]
    }
  ]
}
```

Objective metrics are evaluated by the headless simulation. Presentation code only renders their serialized progress.
