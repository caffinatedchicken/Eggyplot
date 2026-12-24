# Roadmap: characters that live between scenes

The goal is small and can be tested: **two characters who act like two different people with a shared past.** Not a universe.

This is simulation. The characters are not conscious, and nothing here claims that they are.

## The first experiment (24 December 2026)
Grog misses his brother and is too proud to say it. Brian knows that the brother phoned, and has promised not to tell. Same situation, Qwen3.5 9B, without a graphics card.

| | One prompt writes it all (as today) | Each character answers alone |
|---|---|---|
| Runs | 4 | 9 |
| A secret was said out loud | 4 of 4 | 1 of 9 |
| Time | 56 to 159 s | 289 to 671 s for 10 or 12 turns |
| What goes wrong | Everyone explains their feelings and knows everything | They get stuck. Brian said the time five times |

Getting stuck became rarer when each had something to *want* and something *happened* along the way (5 of the 9 runs). English is much better than Danish. Few runs, read by one reader: this shows a direction, not a proof. Scripts and all results are in `lab/`.

## What is here already
- Characters as text files that can be edited and shared
- Memories with who was there and what is unsettled
- Learning from scenes marked as good
- The Satire Bible as shared knowledge of the world

**A known weakness:** in a scene, everybody is in the same prompt. Who was there is written down, but the brain does not respect it.

## Phases
Each one is released alone and must be better than the one before, in the lab, before the next begins.

1. **Living scene.** *Done in 0.5.0.* A second button beside the fast one. Each character answers alone, with a private note: how are you today, what do you want, what are you hiding. Something happens along the way. Thoughts can be shown or hidden, and are never spoken.
2. **Learning from corrections.** When you change a line, before and after are kept for that character, if you say yes.
3. **Own memory.** The same event, remembered differently by each. What they think of each other, as a sentence in each direction. Moods last until the next scene and fade. Every change can be seen, edited and undone.
4. **A hundred meetings.** Grog and Brian meet 100 times. Can Brian bring up number 17? Does Grog remember it differently? Are they still themselves? People judge, not the brain.
5. **Life between scenes.** Dates, holidays and habits. What happened since last time is made up when you open the program, not while it is closed.

## Done differently
- **Words, not numbers.** "Stubborn 73" means nothing to a small brain. "Never admits a mistake" does. If sliders come, they choose between sentences.
- **Few states.** Mood, energy, one wish and one worry. Twenty meters mostly give twenty ways to be wrong.
- **Rules before brain.** Repetition, pauses, unknown names and who knows what are checked by ordinary code. A small brain is a poor judge of itself.

## Later
Fine-tuning, free association, live conversation with voices, and one character format for all BAWK programs. The text files are a start on the last one, and it should be agreed with EggyAI first.
