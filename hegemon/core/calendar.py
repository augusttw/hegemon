"""Calendar and game time management."""
from pydantic import BaseModel, Field

MONTH_NAMES = [
    "Janeiro", "Fevereiro", "Março", "Abril",
    "Maio", "Junho", "Julho", "Agosto",
    "Setembro", "Outubro", "Novembro", "Dezembro"
]


class GameDate(BaseModel):
    """Tracks game calendar time where 1 tick = 1 week."""
    year: int = 2030
    week: int = 1  # 1 to 52
    total_weeks: int = 0

    @property
    def quarter(self) -> int:
        """Quarter 1..4 based on 13 weeks per quarter."""
        return min(4, ((self.week - 1) // 13) + 1)

    @property
    def month_index(self) -> int:
        """Month 1..12 based on approx 4.33 weeks per month."""
        idx = int((self.week - 1) * 12 / 52)
        return min(11, max(0, idx))

    @property
    def month_name(self) -> str:
        return MONTH_NAMES[self.month_index]

    def advance_week(self) -> tuple[bool, bool, bool]:
        """
        Advances by 1 week.
        Returns (is_month_end, is_quarter_end, is_year_end).
        """
        self.total_weeks += 1
        prev_month = self.month_index
        prev_quarter = self.quarter
        
        self.week += 1
        is_year_end = False
        if self.week > 52:
            self.week = 1
            self.year += 1
            is_year_end = True

        new_month = self.month_index
        new_quarter = self.quarter
        
        is_month_end = (new_month != prev_month) or is_year_end
        is_quarter_end = (new_quarter != prev_quarter) or is_year_end
        
        return is_month_end, is_quarter_end, is_year_end

    def advance(self) -> tuple[bool, bool, bool]:
        """Alias for advance_week()."""
        return self.advance_week()

    def formatted(self) -> str:
        """Concise format: 'Sem 12 • Março 2030 (Q1)'"""
        return f"Sem {self.week:02d} • {self.month_name} {self.year} (Q{self.quarter})"

    def short_str(self) -> str:
        """Very compact format: 'W12 Y2030'"""
        return f"W{self.week:02d} Y{self.year}"

    def __str__(self) -> str:
        return self.formatted()
