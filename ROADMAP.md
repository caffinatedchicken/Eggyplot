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

## The second experiment: a world that keeps track (24 December 2026)
Brian's keys are under the sofa. Brian thinks Grog stole them, Grog thinks they are in his protein tub, and Trog has no idea. 36 scenes of 12 turns with Qwen3.5 2B and 9B, in English and Danish, run three ways:

- **A** as in 0.5: the last 24 lines are fed back, and actions are free text
- **B** only the last 6 lines
- **C** the last 6 lines, and a world kept by ordinary code. Each turn the character chooses among the actions that are possible right now, and the code carries them out

What it showed:
- **The world holds in C, by design.** Nobody can take what is not there, and a broken cup stays broken, also with 2B. In A the cup was in Trog's trousers and in Brian's hand as it suited them.
- **What they say does not follow by itself.** "The keys are not here", says Brian, just after finding them.
- **C is less alive.** Without a reason to stop, they took the keys from each other again and again. The odd small gestures from A were gone.
- **Feeding back less did not help.** Repetition was low in all three (0 to 12 percent of the phrases), so there was little to win. The loops seen earlier came from the characters' own example lines, not from the script.

So: keep the free gestures, and add the world beside them for the things that matter.

## What is here already
- Characters as text files that can be edited and shared
- Memories with who was there and what is unsettled
- Learning from scenes marked as good
- The Satire Bible as shared knowledge of the world

**A known weakness:** in a scene, everybody is in the same prompt. Who was there is written down, but the brain does not respect it.

## Phases
Each one is released alone and must be better than the one before, in the lab, before the next begins.

1. **Living scene.** *Done in 0.5.0.* A second button beside the fast one. Each character answers alone, with a private note: how are you today, what do you want, what are you hiding. Something happens along the way. Thoughts can be shown or hidden, and are never spoken.
2. **A small world.** Three to five things that matter, where they are, who owns them, and whether they are whole. Code knows the truth. Characters may be wrong about it. A free gesture every turn, and a real action only now and then. When a wish comes true, the character gets on with something else.
3. **Learning from corrections.** When you change a line, before and after are kept for that character, if you say yes. You may add why.
4. **Own memory and unfinished business.** The same event, remembered differently by each, and what they *believe*, which may be wrong. A memory that is not settled wakes up when somebody mentions it: Igor's parcel, Brian's cup. Moods last until the next scene and fade. Every change can be seen, edited and undone.
5. **A hundred meetings.** Grog and Brian meet 100 times. Can Brian bring up number 17? Does Grog remember it differently? Are they still themselves? People judge, not the brain.
6. **Ripples and life between scenes.** Something Grog heard reaches Brian by way of Trog, a little wrong. Dates, holidays and habits. Worked out when you open the program, a few steps at a time, not while it is closed.

## Done differently
- **Words, not numbers.** "Stubborn 73" means nothing to a small brain. "Never admits a mistake" does. If sliders come, they choose between sentences.
- **Few states.** Mood, energy, one wish and one worry. Twenty meters mostly give twenty ways to be wrong.
- **Few rules per character.** Long lists of "must always" get read aloud by a small brain, just like the example lines. Two or three are enough, and "must never" is checked by code where it can be.
- **One kind of memory, with marks.** Who knows it, how much it matters, is it settled, is it true. Ten kinds of memory would mostly be ten places to look.
- **Wrong on purpose, never by accident.** A rumour is stored as what somebody believes, beside the truth and never instead of it.
- **Rules before brain.** Repetition, pauses, unknown names and who knows what are checked by ordinary code. A small brain is a poor judge of itself.

See [RESEARCH.md](RESEARCH.md) for how others do it, and seven proposals.

## Later
Fine-tuning, free association, live conversation with voices, and one character format for all BAWK programs. The text files are a start on the last one, and it should be agreed with EggyAI first.
