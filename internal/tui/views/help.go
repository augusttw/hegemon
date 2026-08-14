package views

import "strings"

// RenderHelp renders the comprehensive gameplay shortcuts and mechanics guide.
func RenderHelp(width int) string {
	var b strings.Builder

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString("║                             HEGEMON // EXECUTIVE COMMAND MANUAL                             ║\n")
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║                                                                                              ║\n")
	b.WriteString("║  NAVIGATION & TIME ADVANCEMENT:                                                              ║\n")
	b.WriteString("║  • [Tab] / [Shift+Tab]   Cycle through primary management screens                            ║\n")
	b.WriteString("║  • [1] - [0]             Jump directly to numbered screen tab                                ║\n")
	b.WriteString("║  • [n] / [Space]         Advance simulation by 1 Week (1 Turn)                               ║\n")
	b.WriteString("║  • [N]                   Fast-Forward 4 Weeks (1 Month)                                      ║\n")
	b.WriteString("║  • [Up] / [Down]         Navigate selection lists and items                                  ║\n")
	b.WriteString("║  • [s]                   Save Campaign Menu                                                  ║\n")
	b.WriteString("║  • [l]                   Load Campaign Menu                                                  ║\n")
	b.WriteString("║  • [?]                   Toggle this Help & Controls Overlay                                 ║\n")
	b.WriteString("║  • [q] / [Ctrl+C]        Exit Game                                                           ║\n")
	b.WriteString("║                                                                                              ║\n")
	b.WriteString("║  CORPORATE & FINANCIAL ACTIONS:                                                              ║\n")
	b.WriteString("║  • In [2: Corp]:      [d] Issue Bank Loan  [r] Repay Debt  [b] Share Buyback                 ║\n")
	b.WriteString("║  • In [3: Divisions]: [q] Boost Quality  [t] Upgrade Tech  [m] Brand  [e] Distribution Reach ║\n")
	b.WriteString("║  • In [4: R&D]:       [Enter] Launch active research project into selected tech              ║\n")
	b.WriteString("║  • In [7: Intel]:     [e] Espionage  [s] Regulatory Wire  [a] Counter-Intel Audit            ║\n")
	b.WriteString("║  • In [8: Politics]:  [l] Deploy Political Lobbying Counsel ($25M)                           ║\n")
	b.WriteString("║                                                                                              ║\n")
	b.WriteString("║  CORE DYNAMICS:                                                                              ║\n")
	b.WriteString("║  • Market Share is calculated from (Quality/Price), Tech Advantage, Brand, and Distribution. ║\n")
	b.WriteString("║  • Autonomous AI Megacorporations invest, launch R&D, and compete using utility scoring.    ║\n")
	b.WriteString("║  • Dynastic heirs inherit your empire when your protagonist passes away.                     ║\n")
	b.WriteString("║                                                                                              ║\n")
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  Press [Esc] or [?] to close this help window.                                               ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}
