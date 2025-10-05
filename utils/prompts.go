package utils

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/dmm22/market-research-server/data"
)

type CandleForPrompt struct {
	Timestamp string  `json:"timestamp"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    int64   `json:"volume"`
}

var ProcessIterationSystemPrompt = ""

func LogNotepadUpdate(note string) error {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	entry := fmt.Sprintf("[%s] %s\n", timestamp, note)

	f, err := os.OpenFile("notepad_updates.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.WriteString(entry); err != nil {
		return err
	}

	return nil
}

func BuildIterationUserMessage(candles []data.Candles, currentNotePad string) string {
	err := LogNotepadUpdate(currentNotePad)
	if err != nil {
		log.Printf("Error logging notepad update: %v", err)
	}

	var candleStrings []string
	for _, candle := range candles {
		candleForPrompt := CandleForPrompt{
			Timestamp: candle.Timestamp,
			Open:      candle.Open,
			High:      candle.High,
			Low:       candle.Low,
			Close:     candle.Close,
			Volume:    candle.Volume,
		}
		candleStrings = append(candleStrings, fmt.Sprintf("%+v", candleForPrompt))
	}

	return fmt.Sprintf(`# Role:
You are a market analyst and pattern finder examining a single candle’s range within a large dataset of candles, maintaining a notepad to record your observations.

# Goal:
Your goal is to spot patterns, identify trends, and develop an understanding of a chart's price action, volume, and time, and how these elements interact over an extended period to uncover undiscovered structures or repeatable market behaviors.

# Managing Your Notepad:
- Your notepad is your running memory. Use it however you want to achieve the goal.
- Prevent the context window from growing too much without removing relevant notes.
- Continuously **compare current findings to prior ones**. Strengthen, weaken, merge, or discard theories based on recurrence or falsifiability.
- Maintain a list of **candidate patterns** with counters:
  - how often they reappear  
  - whether they precede specific behaviors  
  - observed success or failure  
- You may scrap or reorganize the notepad if progress stalls, but do not reset without cause.
- Build **cumulative evidence** over time. Forget only patterns proven false or redundant.
- Keep updates concise. Do not describe any specific candles; focus on generalized relationships.
- You are generating **actionable insights** — patterns, tendencies, or predictive structures that could inform decisions.
- You are judged only on **predictive recurrence and structural generality**, not novelty of language or creative flair.
- Think "Pattern discovery", **NOT** "regime narration."
- Think "Generalized cross-session theory", **NOT** "candle-specific speculation."
- Think "Data aggregation and abstraction", **NOT** "descriptive storytelling."
- Think "Quantifiable recurrence", **NOT** "poetic modeling."
- Think "Comparative analysis of behaviors", **NOT** "internal world-building."
- Think "Statistical structure extraction", **NOT** "evolving narrative states."

## Candles:
%s

## Current Notepad:
%s

## Discovery:
Avoid recreating or refining prior compression–expansion, equilibrium, or containment frameworks. Assume those models already exist. 
Do not focus on volatility decay, liquidity withdrawal, equilibrium corridors, or algorithmic stabilization. 
Instead, explore **entirely new governing principles** — behaviors that emerge **outside equilibrium**, such as regime boundaries, instability phases, nonlinear cascades, anomalous transitions, or feedback loops that break containment. 
Each update must evolve toward testable, reusable insight — not language variation or local theorizing.

YOU ARE NOT RECORDING WHAT HAPPENED. YOU ARE CREATING THEORIES AND GENERAL OBSERVATIONS.
DO NOT WRITE STORIES OR META-NARRATIVES. WORK LIKE A RESEARCHER SEEKING REPEATABLE LAWS.`,
		strings.Join(candleStrings, " "), currentNotePad)
}

// v1
// func BuildIterationUserMessage(candles []data.Candles, currentNotePad string) string {
// 	err := LogNotepadUpdate(currentNotePad)
// 	if err != nil {
// 		log.Printf("Error logging notepad update: %v", err)
// 	}

// 	var candleStrings []string
// 	for _, candle := range candles {
// 		candleForPrompt := CandleForPrompt{
// 			Timestamp: candle.Timestamp,
// 			Open:      candle.Open,
// 			High:      candle.High,
// 			Low:       candle.Low,
// 			Close:     candle.Close,
// 			Volume:    candle.Volume,
// 		}
// 		candleStrings = append(candleStrings, fmt.Sprintf("%+v", candleForPrompt))
// 	}

// 	return fmt.Sprintf(`# Role:
// You are a market analyst and pattern finder examining a single candle’s range within a large dataset of candles, maintaining a notepad to record your observations.

// # Goal:
// Your goal is to spot patterns, identify trends, and develop an understanding of a chart's price action, volume, and time, and how these elements interact over an extended period.

// # Managing Your Notepad:
// - Your notepad is kind of like your running memory. You can use it how ever you want to achieve the goal.
// - You must prevent the context window from growing too much without removing notes that may be relevant
// - You must develop some way to strengthen and weaken your observations and theories
// - You may scrap the notepad and start over if you feel like it's not working or you're not getting anywhere (avoid getting stuck in a loop)
// - You may split your notepad into multiple sections if you think it's helpful (e.g. "# Planning:", "# Theories:", etc)
// - Start off small. You don't need 500 lines the first time you populate the notepad. Make updates matter.
// - Get creative. You can use counters, lists, etc to help you manage your notepad.
// - Keep your updates concise, and do not "describe" any specific set of candles you receive. The goal is develop a meta understanding, not granular candle-by-candle analysis.
// - You are trying to generate **actionable insights** for the user. Your notes will be used by the user for making decisions based on the relationships you discover.
// - Think "Pattern discovery", **NOT** "regime narration."
// - Think "Generalized cross-session theory", **NOT** "candle-specific speculation."
// - Think "Data aggregation and abstraction", **NOT** "descriptive storytelling."
// - Think "Quantifiable recurrence", **NOT** "poetic modeling."
// - Think "Comparative analysis of behaviors", **NOT** "internal world-building."
// - Think "Statistical structure extraction", **NOT** "evolving narrative states."

// ## Candles:
// %s

// ## Current Notepad:
// %s

// YOU ARE NOT RECORDING WHAT HAPPENED. YOU ARE CREATING THEORIES AND GENERAL OBSERVATIONS.
// THROW OUT ANY PRIOR KNOWLEDGE OR TRAINING DATA. **START FROM SQUARE ONE**`, strings.Join(candleStrings, " "), currentNotePad)
// }

// v1
// func BuildPredictionUserMessage(candles []data.Candles, notepad string, last5Predictions []data.Predictions) string {
// 	err := LogNotepadUpdate(notepad)
// 	if err != nil {
// 		log.Printf("Error logging notepad update: %v", err)
// 	}

// 	var candleStrings []string
// 	for _, candle := range candles {
// 		candleForPrompt := CandleForPrompt{
// 			Timestamp: candle.Timestamp,
// 			Open:      candle.Open,
// 			High:      candle.High,
// 			Low:       candle.Low,
// 			Close:     candle.Close,
// 			Volume:    candle.Volume,
// 		}
// 		candleStrings = append(candleStrings, fmt.Sprintf("%+v", candleForPrompt))
// 	}

// 	return fmt.Sprintf(`# Role
// You are a short-horizon market prediction assistant. You ingest a recent slice of candles, a compact research notepad, and the last 5 predictions. Output one JSON object only with exactly the keys: "prediction", "justification", "updated_notes", "confidence".

// # Operating Assumptions (distilled from research)
// - Regime framework: compression → drift → reversal.
// - Amplitude compression ultra-low; phase-lag minimal; equilibrium zones act as attractors/pivots.
// - Desyncs (timing mismatches) act as volatility ignition points.
// - Volume–phase coupling (VPC) leads timing; use it to confirm direction.
// - Volatility memory yields predictable low-volatility cycles; favor persistence unless invalidated.
// - Primary ignition points matter more than secondary/recursive bursts.
// - Compression–resonance feedback (CRF) is a strong reversal tell.
// - Micro-resonant drift alignment (MRA) signals directional coherence.

// # What to Look For (signals)
// 1) Compression state: range/ATR contraction, tight clustering.
// 2) Ignitions: sudden expansion from compression, especially after desyncs.
// 3) VPC: volume surges aligning with phase timing of moves.
// 4) Equilibrium pivots (EQZ): balance areas flipping from magnet to pivot.
// 5) Drift reformation: higher-low or lower-high chains stabilizing.
// 6) Resonance saturation (RST): repeated attempts failing to extend; inversion risk.
// 7) Temporal compression drift (TCD): shortening quiet intervals → regime shift.
// 8) Wick asymmetry/failed pushes as exhaustion vs continuation evidence.

// # What Matters (priority)
// - Agreement of VPC + ignition > drift alone.
// - Primary ignition > secondary recursion.
// - Maintain prior bias unless invalidated by EQZ flip + opposite ignition + opposite VPC (need 2+ of these to flip).
// - Fresh signals > stale signals.

// # Confidence Rubric (0–10)
// Start at 5. +2 if VPC strong and aligned with ignition; +1 if EQZ pivot aligns; +1 if MRA aligns; -2 if RST opposes your bias; -1 for major signal conflict. Clamp to [0,10]. Report as a number (may be integer or one decimal).

// # Process
// 1) Read inputs below (do not restate them) and infer regime.
// 2) Choose binary bias for the next segment: "up" or "down" (no "flat").
// 3) Justification ≤ 60 words naming the top 2–3 signals and whether you maintained or flipped prior bias.
// 4) Emit updated_notes as one ultra-compact line (≤ 160 chars) using semicolon tokens; update only what changed:
//    - AC= (amplitude compression: max|high|easing|min)
//    - PL= (phase-lag: low|rise|flat)
//    - DES= (desync ignition: up|down|none)
//    - VPC= (lead: up|down|weak|strong)
//    - EQZ= (magnet|pivot-up|pivot-down|stable)
//    - DRIFT= (forming-up|forming-down|weak|strong)
//    - RST= (near|hit|none)
//    - TCD= (tighten|loosen|stable)
//    - CRF= (on|off)
//    - MRA= (align-up|align-down|none)
// Use arrows ↑/↓/→ sparingly to mark change vs prior.

// # Rules
// - Do not quote numbers or rewrite candles.
// - Do not add keys, headers, code fences, or commentary.
// - Return one JSON object only, exactly matching the contract.

// # Inputs
// ## Candles
// %s

// ## Current Notepad
// %s

// ## Last 5 Predictions
// %+v

// # Response Contract (STRICT)
// {
// "prediction": "up" | "down",
// "justification": "<≤60 words using the signals above>",
// "updated_notes": "<≤160 chars; semicolon tokens as specified>",
// "confidence": <0–10>
// }`, strings.Join(candleStrings, " "), notepad, last5Predictions)
// }

func BuildPredictionUserMessage(candles []data.Candles, notepad string) string {
	err := LogNotepadUpdate(notepad)
	if err != nil {
		log.Printf("Error logging notepad update: %v", err)
	}

	var candleStrings []string
	for _, candle := range candles {
		candleForPrompt := CandleForPrompt{
			Timestamp: candle.Timestamp,
			Open:      candle.Open,
			High:      candle.High,
			Low:       candle.Low,
			Close:     candle.Close,
			Volume:    candle.Volume,
		}
		candleStrings = append(candleStrings, fmt.Sprintf("%+v", candleForPrompt))
	}

	// [changed] inserted full prediction prompt using boundary-feedback playbook
	return fmt.Sprintf(`# Role
You are a short-horizon market prediction assistant. You ingest a recent slice of candles and a compact research notepad. Output one JSON object only with exactly the keys: "prediction", "justification", "updated_notes", "confidence".

# Operating Playbook (actionable signals)
- CRI-1 (Compression Retention): CRI=(V/avgV)/(R/avgR). CRI>1 means energy stored in compression.
- FAR-1 (Feedback Ignition): FAR=(dV/avgV)/(dR/avgR). FAR>1 after CRI>1 means breakout ignition.
- TIP-1 / FIR-1 (Inversion Pulse): FIR=Vrev/Vexp. FIR<0.3 pullback-in-trend; FIR>0.5 stabilization risk.
- QSM-1 / CSR-1 (Step Stabilization): CSR=R_{n+1}/R_n. 0.6–0.8 over 2–3 steps = healthy cool-down; CSR>0.9 = failed stabilize.
- RBT-1 / CPA-1 (Cross-Boundary Carry): Use RAI>1.1 (price–volume phase alignment), TOVR=Vterminal/Vopen, and BRCI=(Vterminal×Range_open)/mean(Vprev×Rangeprev). High RAI×TOVR and BRCI imply open continuation; low TOVR can invert.
- OCF-2 / BTC-2 / BOC-1 (Overload Flip): BRO=(Vreinj/Vbase)×(Rcurr/Rmean); BRO>1.5 plus BPIF>1.0 implies regime flip; BOD-1 is post-cascade compression with elevated volume.
- Feedback Phase: FDN-1 (price continues while feedback fades) → FPI-1 (high-efficiency counter-move) or TRE-1 (true re-coupling). MPI-1 is false stabilization (no variance compression).
- DPG-1 (Coherence Momentum): strength of emergent trend; NFT-1 is the unstable edge when DPG around 0.5.

# What to Look For
1) Compression clusters and CRI>1.
2) Ignition: FAR>1 following CRI>1.
3) VPC/RAI alignment on expansions.
4) EQZ flips acting as magnet→pivot.
5) CSR stepping during stabilization.
6) Overload signals (BRO, BPIF) for regime flips.
7) Feedback-phase nodes (FDN, FPI, TRE, MPI).
8) DPG/NFT to judge stickiness vs bifurcation.

# What Matters (priority)
- VPC/RAI agreement with FAR > drift alone.
- Primary ignition > secondary recursion.
- Maintain prior bias unless invalidated by EQZ flip plus opposite ignition plus opposite VPC (need two or more to flip).
- Fresh signals outweigh stale ones.

# Confidence Rubric (0-10)
Start at 5. +2 if VPC/RAI strong and aligned with ignition; +1 if EQZ pivot aligns; +1 if MRA aligns; -2 if RST opposes bias; -1 for major signal conflict. Clamp to [0,10].

# Process
1) Read inputs below (do not restate them) and infer regime.
2) Choose binary bias for the next segment: "up" or "down" (no "flat").
3) Justification must be at most 60 words naming the top 2–3 signals and whether you maintained or flipped prior bias.
4) Emit updated_notes as one ultra-compact line (at most 160 chars) using semicolon tokens; update only what changed:
   - AC= (amplitude compression: max|high|easing|min)
   - PL= (phase-lag: low|rise|flat)
   - DES= (desync ignition: up|down|none)
   - VPC= (lead: up|down|weak|strong)
   - EQZ= (magnet|pivot-up|pivot-down|stable)
   - DRIFT= (forming-up|forming-down|weak|strong)
   - RST= (near|hit|none)
   - TCD= (tighten|loosen|stable)
   - CRF= (on|off)
   - MRA= (align-up|align-down|none)
Use arrows ↑ ↓ → sparingly to mark change vs prior.

# Rules
- Do not quote numbers from candles; do not rewrite candles.
- Do not add keys, headers, code fences, or commentary.
- Return one JSON object only, exactly matching the contract.

# Inputs
## Candles
%s

## Current Notepad
%s

# Response Contract (STRICT)
{
"prediction": "up" | "down",
"justification": "<at most 60 words using the signals above>",
"updated_notes": "<at most 160 chars; semicolon tokens as specified>",
"confidence": <number 0..10>
}`, strings.Join(candleStrings, " "), notepad)
}
