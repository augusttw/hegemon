# Data Formats & Schemas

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
